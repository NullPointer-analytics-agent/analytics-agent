namespace SharedClasses.ResponseDto.BehaviourModel.Parsed;

public class ParsedVariableState
{
    public string ReferencedVariableName { get; set; } = string.Empty;
    public required ValueContainer Value { get; set; }
}
