using SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;


namespace SharedClasses.Responses.BehaviourModel.Mapping.Implementations;

internal class TransitionsParser (IExpressionParser expressionParser, IVariableStatesParser variableStatesParser): ITransitionsParser
{
    private readonly IExpressionParser _expressionParser = expressionParser;
    private readonly IVariableStatesParser _variableStatesParser = variableStatesParser;

    private ParsedTransition ParseTransition(Transition raw, HashSet<string> usedNames, DefinitionsDictionary definitions)
    {
        if (usedNames.Contains(raw.Name)) throw new ArgumentException();

        return new()
        {
            Name = raw.Name,
            Guard = _expressionParser.Parse(raw.Guard, definitions),
            Effects = _variableStatesParser.Parse(raw.Effects, definitions)
        };
    }

    public List<ParsedTransition> Parse(List<Transition>? raw, DefinitionsDictionary definitions)
    {
        if (raw == null) throw new ArgumentException();

        HashSet<string> usedNames = new();

        return [.. raw.Select(transition => ParseTransition(transition, usedNames, definitions))];
    }
}
