using SharedClasses.Responses.BehaviourModel.Mapping;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;

internal interface IPropertiesParser
{
    public List<ParsedProperty> Parse(List<Property>? raw, DefinitionsDictionary definitions);
}
