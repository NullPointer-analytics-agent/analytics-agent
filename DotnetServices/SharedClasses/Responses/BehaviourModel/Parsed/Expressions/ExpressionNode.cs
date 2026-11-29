namespace SharedClasses.Responses.BehaviourModel.Parsed.Expressions;


public enum ExpressionTreeNodeType
{
    And, Or, Not,

    Eq, Neq, Gt, Lt, Gte, Lte,

    // In,
    VariableReference, ConstantValue
}

public class ExpressionNode
{


    public ExpressionTreeNodeType NodeType { get; set; }


    //for Not
    public ExpressionNode? UnaryChild { get; set; }


    //for other operators
    public ExpressionNode? LeftChild { get; set; }
    public ExpressionNode? RightChild { get; set; }


    //for VariableReference
    public string? ReferencedVariableName { get; set; }


    //for ConstantValue
    public ValueContainer? Value { get; set; }

    //for In
    //public List<string>? EnumValues { get; set; }

}
