using SharedClasses.Responses.BehaviourModel.Mapping;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;

internal interface IVariableStatesParser
{
    List<ParsedVariableState> Parse(List<VariableState>? raw, DefinitionsDictionary definitions);
}
