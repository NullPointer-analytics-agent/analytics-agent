using System.Text.Json.Serialization;

namespace SharedClasses.Responses.BehaviourModel.Parsed.Expressions;


public enum ExpressionTreeNodeType
{
    And, Or, Not,

    Equal, NotEqual, Greater, Less, GreaterOrEqual, LessOrEqual,

    // In,
    VariableReference, ConstantValue
}

public class ExpressionTreeNode
{


    public ExpressionTreeNodeType NodeType { get; set; }


    //for Not
    public ExpressionTreeNode? UnaryChild { get; set; }


    //for other operators
    public ExpressionTreeNode? LeftChild { get; set; }
    public ExpressionTreeNode? RightChild { get; set; }


    //for VariableReference
    public string? ReferencedVariableName { get; set; }


    //for ConstantValue
    public ValueContainer? Value { get; set; }

    //for In
    //public List<string>? EnumValues { get; set; }


    [JsonIgnore] public bool IsUnaryLogicOperator => NodeType switch
    {
        ExpressionTreeNodeType.Not => true,
        _ => false,
    };

}
