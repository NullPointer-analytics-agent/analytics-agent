using SharedClasses.Responses.BehaviourModel.Parsed;

namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal abstract class Token;


internal enum OperatorType { And, Or, Not, LeftBracket, RightBracket }
internal class Operator(OperatorType operatorType) : Token
{

    public OperatorType OperatorType { get; set; } = operatorType;
    public bool IsUnaryOperator => OperatorType == OperatorType.Not;
    public bool IsBracket => OperatorType == OperatorType.LeftBracket || OperatorType == OperatorType.RightBracket;
    public bool IsLogicOperator => !IsBracket;
}



internal enum CompareOperatorType { Equal, NotEqual, Greater, Less, GreaterOrEqual, LessOrEqual }
internal class Compare : Token
{
    public required string ReferencedVariableName { get; set; }
    public CompareOperatorType OperatorType { get; set; }
    public required ValueContainer Value { get; set; }

    public bool LeftIsVariable { get; set; }
}

