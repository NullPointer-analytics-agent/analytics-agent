using Microsoft.SemanticKernel;
using SharedClasses.Responses;
using SharedClasses.Responses.Misc;
using SharedClasses.Requests;

namespace LlmService;

public static class ChatEndpoints
{
    public static IEndpointRouteBuilder MapLLMChatEndpoints(this IEndpointRouteBuilder app)
    {
        RouteGroupBuilder group = app.MapGroup("api/chat");
        group.MapPost("/", GenerateModelAsync);
        group.MapPost("/explain", ExplainAsync);
        return app;
    }


    private static async Task GenerateModelAsync(
        HttpContext context,
        Kernel kernel,
        IPromptHandler handler, 
        UserRequestDto userRequest,
        CancellationToken connectionToken
    )
    {
        string userPrompt = userRequest.Prompt;

        context.Response.ContentType = "text/x-ndjson; charset=utf-8";
        
        IAsyncEnumerable<ResponseDtoBase> response = handler.GenerageModelAsync(
            userPrompt,
            connectionToken
        );

        await context.SendDtoAsync(new MessageDto(MessageType.RequestStarted), connectionToken);
        await foreach (ResponseDtoBase part in response)
        {
            await context.SendDtoAsync(part, connectionToken);
        }
    }


    private static async Task ExplainAsync(
        HttpContext context,
        Kernel kernel,
        IPromptHandler handler,
        ExplanationRequestDto request,
        CancellationToken connectionToken
    )
    {
        context.Response.ContentType = "text/x-ndjson; charset=utf-8";

        IAsyncEnumerable<ResponseDtoBase> response = handler.ExplainAsync(
            request,
            connectionToken
        );

        await context.SendDtoAsync(new MessageDto(MessageType.RequestStarted), connectionToken);
        await foreach (ResponseDtoBase part in response)
        {
            await context.SendDtoAsync(part, connectionToken);
        }
    }

}