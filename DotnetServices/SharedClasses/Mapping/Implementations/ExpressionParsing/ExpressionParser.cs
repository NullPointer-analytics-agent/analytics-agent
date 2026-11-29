using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed;


namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal class ExpressionParser (IValueParser valueParser): IExpressionParser
{
    private readonly IValueParser _valueParser = valueParser;

    public ParsedExpression? Parse(string? raw, DefinitionsDictionary definitions)
    {
        
        if (raw == null) return null;

        List<Token>? tokens = TokensParser.Parse(raw, definitions, _valueParser);

        if(tokens == null) return null;

        return null;
    }
}
