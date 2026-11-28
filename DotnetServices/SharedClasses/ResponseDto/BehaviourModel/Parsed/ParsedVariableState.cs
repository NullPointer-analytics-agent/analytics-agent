namespace SharedClasses.ResponseDto.BehaviourModel.Parsed;

public class ParsedVariableState
{
    public string ReferencedVariableName { get; set; } = string.Empty;
    public string? EnumValue { get; set; }
    public int? IntValue { get; set; }
    public bool? BoolValue { get; set; }
}
