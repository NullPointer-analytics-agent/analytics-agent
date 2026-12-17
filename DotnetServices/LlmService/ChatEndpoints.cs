using Microsoft.SemanticKernel;
using SharedClasses.Responses;
using SharedClasses.Responses.Misc;
using SharedClasses.Requests;

namespace LlmService;

public static class ChatEndpoints
{
    public static IEndpointRouteBuilder MapLlmChatEndpoints(this IEndpointRouteBuilder app)
    {
        RouteGroupBuilder group = app.MapGroup("api/chat");
        group.MapPost("/", GenerateModelAsync);
        group.MapPost("/generate", GenerateModelAsync);
        group.MapPost("/explain", ExplainAsync);
        group.MapPost("/fix", FixUserPromptAsync);
        return app;
    }


    private static async Task GenerateModelAsync(
        HttpContext context,
        Kernel kernel,
        IPromptHandler handler, 
        GenerateModelRequestDto userRequest,
        CancellationToken connectionToken
    )
    {
        context.Response.ContentType = "text/x-ndjson; charset=utf-8";
        
        IAsyncEnumerable<ResponseDtoBase> response = handler.GenerageModelAsync(
            userRequest.Prompt,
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


    private static async Task FixUserPromptAsync(
        HttpContext context,
        Kernel kernel,
        IPromptHandler handler,
        FixUserPrpmptRequest request,
        CancellationToken connectionToken
    )
    {
        context.Response.ContentType = "text/x-ndjson; charset=utf-8";

        IAsyncEnumerable<ResponseDtoBase> response = handler.FixUserPromptAsync(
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