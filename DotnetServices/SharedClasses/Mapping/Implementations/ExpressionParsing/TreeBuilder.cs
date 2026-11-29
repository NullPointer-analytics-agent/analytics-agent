using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal static class TreeBuilder
{
    public static ExpressionNode Build(List<Token> tokens)
    {
        return new();
    }
}
