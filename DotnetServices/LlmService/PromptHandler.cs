using LlmService.Exceptions;
using Microsoft.SemanticKernel;
using Microsoft.SemanticKernel.ChatCompletion;
using Microsoft.SemanticKernel.Connectors.OpenAI;
using SharedClasses;
using SharedClasses.Abstractions;
using SharedClasses.Exceptions;
using SharedClasses.Requests;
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

    IAsyncEnumerable<ResponseDtoBase> ExplainAsync(
        ExplanationRequestDto request,
        CancellationToken cancellationToken
    );

    IAsyncEnumerable<ResponseDtoBase> FixUserPromptAsync(
        FixUserPrpmptRequest request,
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


    public IAsyncEnumerable<ResponseDtoBase> ExplainAsync(
        ExplanationRequestDto request,
        CancellationToken cancellationToken
    )
    {
        SystemPromptConfig config = _configsManager.GetByName("Explain");

        OpenAIPromptExecutionSettings executionSettings = new()
        {
            Temperature = config.Temperature
        };

        ChatHistory history = [];

        history.AddSystemMessage(config.PromptText);
        history.AddUserMessage(request.UserPrompt);
        history.AddAssistantMessage(Serializer.SerializeManyLines(request.BehaviourModel));
        history.AddAssistantMessage(request.ModelCheckerResult);

        history.AddUserMessage(Serializer.SerializeManyLines(request));

        return GenerateAndParseAnswerAsync<ExplanationResponseDto>(
            history,
            executionSettings,
            cancellationToken
        );
    }
    

    public IAsyncEnumerable<ResponseDtoBase> FixUserPromptAsync(
        FixUserPrpmptRequest request,
        CancellationToken cancellationToken
    )
    {
        SystemPromptConfig config = _configsManager.GetByName("Fix");

        OpenAIPromptExecutionSettings executionSettings = new()
        {
            Temperature = config.Temperature
        };

        ChatHistory history = [];

        history.AddSystemMessage(config.PromptText);
        history.AddUserMessage(request.UserPrompt);
        history.AddAssistantMessage(request.Review);

        foreach(string hint in request.Hints)
        {
            history.AddAssistantMessage(hint);
        }

        return GenerateAndParseAnswerAsync<FixedPromptResponseDto>(
            history,
            executionSettings,
            cancellationToken
        );
    }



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

        ChatHistory history = [];
        history.AddSystemMessage(config.PromptText);
        history.AddUserMessage(userPrompt);

        await foreach (ResponseDtoBase part in GenerateAndParseAnswerAsync<BehaviourModelDto>(history, executionSettings, cancellationToken))
        {
            if(part is BehaviourModelDto behaviourModel)
            {
                if (!behaviourModel.IsValidPrompt)
                {
                    throw new PromptInvalidException(behaviourModel.ReasonIfInvalid ?? "Unknown reason");
                }
                ModelEvidence.Validate(behaviourModel, userPrompt);
                ParsedBehaviourModelDto parsedModel = _behaviourModelMapper.Map(behaviourModel);
                parsedModel.TerminalStates = behaviourModel.TerminalStates;
                yield return parsedModel;
            }
            else
            {
                yield return part;
            }
        }
    }

    private async IAsyncEnumerable<ResponseDtoBase> GenerateAndParseAnswerAsync<T>(
        ChatHistory chatHistory,
        OpenAIPromptExecutionSettings executionSettings,
        [EnumeratorCancellation] CancellationToken connectionToken
    ) where T: ResponseDtoBase
    {
        executionSettings.ResponseFormat = typeof(T);
        StringBuilder jsonBuilder = new();

        await foreach(MessageDto message in GenerateAnswerAsync(chatHistory, executionSettings, connectionToken))
        {
            jsonBuilder.Append(message.Message);
            yield return message;
        }

        T? parsedResponse = Serializer.Deserialize<T>(jsonBuilder.ToString());
        yield return parsedResponse ?? throw new ModelInvalidException("Cannot deserizlize LLM answer");
    }

    private async IAsyncEnumerable<MessageDto> GenerateAnswerAsync(
        ChatHistory chatHistory,
        OpenAIPromptExecutionSettings executionSettings,
        [EnumeratorCancellation] CancellationToken connectionToken = default
    )
    {
        await using IAsyncEnumerator<StreamingChatMessageContent> resultEnumerator = _completionService.GetStreamingChatMessageContentsAsync(
            chatHistory: chatHistory,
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
