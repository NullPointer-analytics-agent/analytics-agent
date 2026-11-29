namespace SharedClasses.ResponseDto.BehaviourModel.Parsed;


public enum ExpressionTreeNodeType
{
    And, Or, Not,

    Eq, Neq, Gt, Lt, Gte, Lte,

    // In,
    VariableReference, ConstantValue
}

public class ParsedExpression
{


    public ExpressionTreeNodeType NodeType { get; set; }


    //for Not
    public ParsedExpression? UnaryChild { get; set; }


    //for other operators
    public ParsedExpression? LeftChild { get; set; }
    public ParsedExpression? RightChild { get; set; }


    //for VariableReference
    public string? ReferencedVariableName { get; set; }


    //for ConstantValue
    public ValueContainer? Value { get; set; }

    //for In
    //public List<string>? EnumValues { get; set; }

}
