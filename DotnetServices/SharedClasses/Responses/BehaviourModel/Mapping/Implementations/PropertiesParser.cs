using SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Responses.BehaviourModel.Mapping.Implementations;

internal class PropertiesParser (IExpressionParser expressionParser): IPropertiesParser
{
    private readonly IExpressionParser _expressionParser = expressionParser;


    private ParsedProperty ParseProperty(Property raw, DefinitionsDictionary definitions)
    {
        return new()
        {
            PropertyType = raw.PropertyType,
            Guard = _expressionParser.Parse(raw.Guard, definitions)
        };
    }

    public List<ParsedProperty> Parse(List<Property>? raw, DefinitionsDictionary definitions)
    {
        if (raw == null) throw new ArgumentException();

        return [.. raw.Select(property => ParseProperty(property, definitions))];
    }
}
