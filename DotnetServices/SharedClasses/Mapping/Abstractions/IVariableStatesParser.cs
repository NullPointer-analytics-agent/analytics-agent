using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Mapping.Abstractions;

internal interface IVariableStatesParser
{
    List<ParsedVariableState> Parse(List<VariableState>? raw, DefinitionsDictionary definitions);
}
