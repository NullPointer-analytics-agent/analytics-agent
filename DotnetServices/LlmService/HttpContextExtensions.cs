using SharedClasses;
using SharedClasses.Responses;

namespace LlmService;

public static class HttpContextExtensions
{
    public static async Task SendDtoAsync(this HttpContext context, ResponseDtoBase? dto, CancellationToken token)
    {
        if (dto == null) return;
        token.ThrowIfCancellationRequested();
        await context.Response.WriteAsync($"{Serializer.SerializeOneLine(dto)}\n", token);
    }
}
