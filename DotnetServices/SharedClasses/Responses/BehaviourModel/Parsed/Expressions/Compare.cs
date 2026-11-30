namespace SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

public enum CompareOperatorType { Equal, NotEqual, Greater, Less, GreaterOrEqual, LessOrEqual }
public class Compare : Token
{
    public string ReferencedVariableName { get; set; } = string.Empty;
    public CompareOperatorType OperatorType { get; set; }
    public ValueContainer Value { get; set; } = new();
    public bool LeftIsVariable { get; set; }
}
