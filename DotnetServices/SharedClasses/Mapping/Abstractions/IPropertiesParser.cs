using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Mapping.Abstractions;

internal interface IPropertiesParser
{
    public List<ParsedProperty> Parse(List<Property>? raw, DefinitionsDictionary definitions);
}
