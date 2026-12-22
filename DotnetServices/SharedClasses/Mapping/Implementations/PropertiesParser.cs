using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Mapping.Implementations;

internal class PropertiesParser (IExpressionParser expressionParser): IPropertiesParser
{
    private readonly IExpressionParser _expressionParser = expressionParser;

    private ParsedProperty ParseProperty(Property raw, DefinitionsDictionary definitions)
    {
        return new()
        {
            PropertyType = raw.PropertyType,
            SourceText = raw.SourceText,
            Guard = _expressionParser.Parse(raw.Guard, definitions)
        };
    }

    public List<ParsedProperty> Parse(List<Property>? raw, DefinitionsDictionary definitions)
    {
        ArgumentNullException.ThrowIfNull(raw);

        return [.. raw.Select(property => ParseProperty(property, definitions))];
    }
}
