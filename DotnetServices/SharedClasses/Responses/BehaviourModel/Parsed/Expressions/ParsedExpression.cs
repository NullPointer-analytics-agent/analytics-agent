namespace SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

public class ParsedExpression
{
    public int TokenListLength { get; set; }
    public List<Token>? Infix { get; set; }
    public List<Token>? Rpn { get; set; }
    public ExpressionTreeNode? TreeRoot { get; set; }
}
