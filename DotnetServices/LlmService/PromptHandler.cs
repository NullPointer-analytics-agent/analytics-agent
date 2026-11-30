using Azure;
using LlmService.Exceptions;
using Microsoft.SemanticKernel;
using Microsoft.SemanticKernel.ChatCompletion;
using Microsoft.SemanticKernel.Connectors.OpenAI;
using SharedClasses;
using SharedClasses.Abstractions;
using SharedClasses.Exceptions;
using SharedClasses.Responses;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;
using SharedClasses.Responses.Misc;
using System.Runtime.CompilerServices;
using System.Text;

namespace LlmService;


public interface IPromptHandler
{
    IAsyncEnumerable<ResponseDtoBase> GenerageModelAsync(
        string userPrompt,
        CancellationToken cancellationToken
    );
}

public class PromptHandler (
    IChatCompletionService completionService,
    IBehaviourModelMapper behaviourModelMapper,
    ISystemPromptsConfigsManager configsManager
): IPromptHandler
{
    private readonly IChatCompletionService _completionService = completionService;
    private readonly IBehaviourModelMapper _behaviourModelMapper = behaviourModelMapper;

    private readonly ISystemPromptsConfigsManager _configsManager = configsManager;




    public async IAsyncEnumerable<ResponseDtoBase> GenerageModelAsync(
        string userPrompt,
        [EnumeratorCancellation] CancellationToken cancellationToken
    )
    {
        SystemPromptConfig config = _configsManager.GetByName("GenerateBehaviourModel");


        OpenAIPromptExecutionSettings executionSettings = new()
        {
            Temperature = config.Temperature
        };

        await foreach(ResponseDtoBase part in GenerateAndParseAnswerAsync<BehaviourModelDto>(userPrompt, config.PromptText, executionSettings, cancellationToken))
        {
            if(part is BehaviourModelDto behaviourModel)
            {
                if (!behaviourModel.IsValidPrompt)
                {
                    throw new PromptInvalidException(behaviourModel.ReasonIfInvalid ?? "Unknown reason");
                }
                ParsedBehaviourModelDto parsedModel = _behaviourModelMapper.Map(behaviourModel);
                yield return parsedModel;
            }
            else
            {
                yield return part;
            }
        }
    }

    private async IAsyncEnumerable<ResponseDtoBase> GenerateAndParseAnswerAsync<T>(
        string userPrompt,
        string systemPrompt,
        OpenAIPromptExecutionSettings executionSettings,
        [EnumeratorCancellation] CancellationToken connectionToken
    ) where T: ResponseDtoBase
    {
        executionSettings.ResponseFormat = typeof(T);
        StringBuilder jsonBuilder = new();

        await foreach(MessageDto message in GenerateAnswerAsync(userPrompt, systemPrompt, executionSettings, connectionToken))
        {
            jsonBuilder.Append(message.Message);
            yield return message;
        }

        T? parsedResponse = Serializer.Deserialize<T>(jsonBuilder.ToString());
        yield return parsedResponse ?? throw new ModelInvalidException("Cannot deserizlize LLM answer");
    }

    private async IAsyncEnumerable<MessageDto> GenerateAnswerAsync(
        string userPrompt,
        string systemPrompt,
        OpenAIPromptExecutionSettings executionSettings,
        [EnumeratorCancellation] CancellationToken connectionToken = default
    )
    {
        ChatHistory history = [];
        history.AddSystemMessage(systemPrompt);
        history.AddUserMessage(userPrompt);

        await using IAsyncEnumerator<StreamingChatMessageContent> resultEnumerator = _completionService.GetStreamingChatMessageContentsAsync(
            chatHistory: history,
            executionSettings: executionSettings,
            cancellationToken: connectionToken
        ).GetAsyncEnumerator(connectionToken);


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

            yield return new MessageDto(MessageType.ChunkRecieved, chunkText);
        }
    }
}
