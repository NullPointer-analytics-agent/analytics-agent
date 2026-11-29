using Microsoft.SemanticKernel;
using Microsoft.SemanticKernel.ChatCompletion;
using SharedClasses.Responses;
using System.Runtime.CompilerServices;
using System.Text;
using LlmService.Exceptions;
using SharedClasses.Responses.BehaviourModel.Raw;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Abstractions;
using SharedClasses.Responses.Misc;
using SharedClasses.Exceptions;

namespace LlmService;


public interface IPromptHandler
{
    IAsyncEnumerable<ResponseDtoBase> GenerateAnswerAsync(
        string userPrompt,
        PromptParameters promptParameters,
        CancellationToken connectionToken = default
    );
}

public class PromptHandler (IChatCompletionService completionService, IBehaviourModelMapper behaviourModelMapper): IPromptHandler 
{
    private readonly IChatCompletionService _completionService = completionService;
    private readonly IBehaviourModelMapper _behaviourModelMapper = behaviourModelMapper;

    public async IAsyncEnumerable<ResponseDtoBase> GenerateAnswerAsync(
        string userPrompt,
        PromptParameters promptParameters,
        [EnumeratorCancellation] CancellationToken connectionToken = default
    )
    { 

        ChatHistory history = [];
        promptParameters.AddSystemPromptsToHistory(history);
        history.AddUserMessage(userPrompt);

        Console.WriteLine("pos1");
        await using IAsyncEnumerator<StreamingChatMessageContent> resultEnumerator = _completionService.GetStreamingChatMessageContentsAsync(
            chatHistory: history,
            executionSettings: promptParameters.PromptExecutionSettings,
            cancellationToken: connectionToken
        ).GetAsyncEnumerator(connectionToken);

        StringBuilder jsonBuilder = new();

        while (true)
        {

            try
            {
                if (!await resultEnumerator.MoveNextAsync()) break;
            }
            catch (Exception ex)
            {
                throw new LlmConnectionErrorException(ex.Message);
            }

            string chunkText = resultEnumerator.Current.ToString();
            jsonBuilder.Append(chunkText);

            yield return new ChunkDto(chunkText);
        }

        BehaviourModelDto? behaviourModel = BehaviourModelDto.FromString(jsonBuilder.ToString());

        if (behaviourModel == null)
        {
            throw new ModelInvalidException("Cannot deserizlize LLM answer");
        }

        if (!behaviourModel.IsValidPrompt)
        {
            throw new PromptInvalidException(behaviourModel.ReasonIfInvalid ?? "Unknown reason");
        }

        ParsedBehaviourModelDto parsedModel = _behaviourModelMapper.Map(behaviourModel);

        yield return parsedModel;
    }
}
