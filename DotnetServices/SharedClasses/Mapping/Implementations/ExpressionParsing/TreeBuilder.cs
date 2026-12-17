using SharedClasses.Exceptions;
using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal static class TreeBuilder
{
    private static ExpressionTreeNode NewCompareOperatorNode(CompareOperatorType type)
    {
        return new()
        {
            NodeType = type switch
            {
                CompareOperatorType.Equal => ExpressionTreeNodeType.Equal,
                CompareOperatorType.NotEqual => ExpressionTreeNodeType.NotEqual,
                CompareOperatorType.Greater => ExpressionTreeNodeType.Greater,
                CompareOperatorType.Less => ExpressionTreeNodeType.Less,
                CompareOperatorType.GreaterOrEqual => ExpressionTreeNodeType.GreaterOrEqual,
                CompareOperatorType.LessOrEqual => ExpressionTreeNodeType.LessOrEqual,
                _ => throw new ModelInvalidException("Invalid parsing - invalid compare operator type")
            }
        };
    }


    private static ExpressionTreeNode NewLogicOperatorNode(LogicOperatorType type)
    {
        return new()
        {
            NodeType = type switch
            {
                LogicOperatorType.And => ExpressionTreeNodeType.And,
                LogicOperatorType.Or => ExpressionTreeNodeType.Or,
                LogicOperatorType.Not => ExpressionTreeNodeType.Not,
                _ => throw new ModelInvalidException("Invalid parsing - invalid logic operator type")
            }
        };
    }

    private static ExpressionTreeNode FromCompare(Compare compare)
    {
        ExpressionTreeNode parentNode = NewCompareOperatorNode(compare.OperatorType);

        ExpressionTreeNode variableNode = new()
        {
            ReferencedVariableName = compare.ReferencedVariableName,
            NodeType = ExpressionTreeNodeType.VariableReference
        };

        ExpressionTreeNode valueNode = new()
        {
            Value = compare.Value,
            NodeType = ExpressionTreeNodeType.ConstantValue
        };

        if (compare.LeftIsVariable)
        {
            parentNode.LeftChild = variableNode;
            parentNode.RightChild = valueNode;
        }
        else
        {
            parentNode.LeftChild = valueNode;
            parentNode.RightChild = variableNode;
        }

        return parentNode;
    }
    public static ExpressionTreeNode Build(List<Token> tokens)
    {
        Stack<ExpressionTreeNode> stack = new();
        foreach(Token token in tokens)
        {
            if(token is Compare compare)
            {
                stack.Push(FromCompare(compare));
            }
            else if(token is LogicOperator logicOperator)
            {
                ExpressionTreeNode node = NewLogicOperatorNode(logicOperator.OperatorType);

                if (node.IsUnaryLogicOperator)
                {
                    node.UnaryChild = stack.Pop();
                }
                else
                {
                    node.RightChild = stack.Pop();
                    node.LeftChild = stack.Pop();
                }
                stack.Push(node);
            }
        }
        if(stack.Count != 1)
        {
            throw new ModelInvalidException($"Expression tree stack final length is not 1 ({stack.Count})");
        }
        return stack.Pop();
    }
}
