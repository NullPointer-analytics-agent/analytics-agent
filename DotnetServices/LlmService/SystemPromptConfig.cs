namespace LlmService;

public class SystemPromptConfig
{
    public string PromptText { get; init; } = string.Empty;
    public float Temperature { get; init; } = 0.5f;
}
