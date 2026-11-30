using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;
using SharedClasses.Exceptions;

namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal class ExpressionParser (IValueParser valueParser): IExpressionParser
{
    private readonly IValueParser _valueParser = valueParser;

    public ParsedExpression? Parse(string? raw, DefinitionsDictionary definitions)
    {
        if (raw == null) return null;
        try
        {
            List<Token>? infix = TokensParser.Parse(raw, definitions, _valueParser);
            if (infix == null) return null;
            List<Token> rpn = RpnBuilder.Build(infix);

            ExpressionTreeNode root = TreeBuilder.Build(rpn);

            return new()
            {
                TokenListLength = infix.Count,
                Infix = infix,
                Rpn = rpn,
                TreeRoot = root
            };
        }
        catch(Exception ex)
        {
            throw new ModelInvalidException($"Source expression: {raw}; Error: {ex.Message}");
        }
    }
}
