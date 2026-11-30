using SharedClasses.Responses.Misc;

using SharedClasses.Exceptions;


namespace LlmService.Exceptions;

public class ExceptionMiddleware: IMiddleware
{
    public async Task InvokeAsync(HttpContext context, RequestDelegate next)
    {
        try
        {
            await next(context);
        }
        catch (PromptInvalidException ex)
        {
            await context.SendDtoAsync(new MessageDto(MessageType.UserPromptInvalid, ex.Message), context.RequestAborted);
        }
        catch (ModelInvalidException ex)
        {
            await context.SendDtoAsync(new MessageDto(MessageType.BehaviourModelInvalid, ex.Message), context.RequestAborted);
        }
        catch (LlmConnectionErrorException ex)
        {
            await context.SendDtoAsync(new MessageDto(MessageType.LlmConnectionError, ex.Message), context.RequestAborted);
        }
        catch (OperationCanceledException) { }
        catch (Exception ex)
        {
            await context.SendDtoAsync(new MessageDto(MessageType.UnknownException, ex.Message), context.RequestAborted);
        }
    }
}
