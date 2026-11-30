using SharedClasses.Exceptions;
using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;


namespace SharedClasses.Mapping.Implementations.ExpressionParsing;

internal static class CompareTokenParser
{
    private static CompareOperatorType ParseCompareOperator(string token)
    {
        return token switch
        {
            "eq" => CompareOperatorType.Equal,
            "neq" => CompareOperatorType.NotEqual,
            "gt" => CompareOperatorType.Greater,
            "lt" => CompareOperatorType.Less,
            "gte" => CompareOperatorType.GreaterOrEqual,
            "lte" => CompareOperatorType.LessOrEqual,
            _ => throw new ModelInvalidException("Invalid compare operator")
        };
    }

    private static bool IsVariableName(string token)
    {
        return token[0] >= 'A' && token[0] <= 'Z';
    }

    private static string TrimQuotes(string rawValue)
    {
        if (rawValue[0] == '\'')
        {
            if (rawValue[^1] != '\'')
            {
                throw new ModelInvalidException("Start quote without end quote");
            }

            return rawValue[1..^1];
        }

        if (rawValue[^1] == '\'')
        {
            throw new ModelInvalidException("End quote without start quote");
        }
        return rawValue;
    }

    public static Compare Parse(string[] rawTokens, DefinitionsDictionary definitions, IValueParser valueParser, ref int index)
    {
        if (rawTokens.Length < index + 3)
        {
            throw new ModelInvalidException("Missing tokens");
        }


        string leftOperand = rawTokens[index];
        index++;

        CompareOperatorType operartorType = ParseCompareOperator(rawTokens[index]);
        index++;

        string rightOperand = rawTokens[index];


        string referencedVariableName = string.Empty;


        bool leftIsVariable = false;

        if (IsVariableName(leftOperand))
        {
            leftIsVariable = true;
            referencedVariableName = leftOperand;

        }
        if (IsVariableName(rightOperand))
        {
            if (referencedVariableName != string.Empty)
            {
                throw new ModelInvalidException("Cannot compare two variables");
            }
            leftIsVariable = false;
            referencedVariableName = rightOperand;
        }

        if (referencedVariableName == string.Empty)
        {
            throw new ModelInvalidException("No variables in compare expression");
        }

        definitions.TryGetValue(referencedVariableName, out VariableDefinition? definition);
        if (definition == null)
        {
            throw new ModelInvalidException("Unknown variable name in expression");
        }

        string rawValue = TrimQuotes(leftIsVariable ? rightOperand : leftOperand);
        ValueContainer value = valueParser.Parse(definition, rawValue);

        return new()
        {
            ReferencedVariableName = referencedVariableName,
            OperatorType = operartorType,
            Value = value,
            LeftIsVariable = leftIsVariable,
        };
    }
}
