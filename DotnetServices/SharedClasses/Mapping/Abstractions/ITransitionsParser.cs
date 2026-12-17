using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;


namespace SharedClasses.Mapping.Abstractions;

internal interface ITransitionsParser
{
    List<ParsedTransition> Parse(List<Transition>? raw, DefinitionsDictionary definitions);
}
