namespace SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

public enum CompareOperatorType { Equal, NotEqual, Greater, Less, GreaterOrEqual, LessOrEqual }
public class Compare : Token
{
    public required string ReferencedVariableName { get; set; }
    public CompareOperatorType OperatorType { get; set; }
    public required ValueContainer Value { get; set; }
    public bool LeftIsVariable { get; set; }
}
