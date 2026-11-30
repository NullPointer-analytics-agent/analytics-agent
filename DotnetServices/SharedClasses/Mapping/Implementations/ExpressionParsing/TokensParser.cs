using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal static class TokensParser
{
    private static Token ParseToken(string[] rawTokens, DefinitionsDictionary definitions, IValueParser valueParser, ref int index)
    {
        return rawTokens[index] switch
        {
            "(" => new LogicOperator(LogicOperatorType.LeftBracket),
            ")" => new LogicOperator(LogicOperatorType.RightBracket),
            "AND" => new LogicOperator(LogicOperatorType.And),
            "OR" => new LogicOperator(LogicOperatorType.Or),
            "NOT" => new LogicOperator(LogicOperatorType.Not),
            _ => CompareTokenParser.Parse(rawTokens, definitions, valueParser, ref index)
        };
    }

    public static List<Token>? Parse(string raw, DefinitionsDictionary definitions, IValueParser valueParser)
    {
        if (string.IsNullOrWhiteSpace(raw)) return null;

        string[] rawTokens = raw.Split();

        List<Token> tokens = [];


        for (int i = 0; i < rawTokens.Length; i++)
        {
            tokens.Add(ParseToken(rawTokens, definitions, valueParser, ref i));
        }

        return tokens;
    }
}
