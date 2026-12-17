namespace SharedClasses.Responses;

public class FixedPromptResponseDto : ResponseDtoBase
{
    public string FixedPrompt { get; set; } = string.Empty;

    public string Comment { get; set; } = string.Empty;
}
