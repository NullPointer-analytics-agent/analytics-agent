using SharedClasses.Responses.BehaviourModel.Parsed;

namespace SharedClasses.Requests;

public class ExplanationRequestDto
{
    public string UserPrompt { get; set; } = string.Empty;
    public ParsedBehaviourModelDto BehaviourModel { get; set; } = new();
    public string ModelCheckerResult { get; set; } = string.Empty;
}
