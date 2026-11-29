using SharedClasses.Responses.BehaviourModel.Mapping;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;


namespace SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;

internal interface ITransitionsParser
{
    List<ParsedTransition> Parse(List<Transition>? raw, DefinitionsDictionary definitions);
}
