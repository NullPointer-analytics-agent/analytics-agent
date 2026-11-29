using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;
using SharedClasses.Exceptions;

namespace SharedClasses.Mapping.Implementations;

internal class TransitionsParser (IExpressionParser expressionParser, IVariableStatesParser variableStatesParser): ITransitionsParser
{
    private readonly IExpressionParser _expressionParser = expressionParser;
    private readonly IVariableStatesParser _variableStatesParser = variableStatesParser;

    private ParsedTransition ParseTransition(Transition raw, HashSet<string> usedNames, DefinitionsDictionary definitions)
    {
        if (!usedNames.Add(raw.Name)) throw new ModelInvalidException("Transition name duplicate");

        return new()
        {
            Name = raw.Name,
            Guard = _expressionParser.Parse(raw.Guard, definitions),
            Effects = _variableStatesParser.Parse(raw.Effects, definitions)
        };
    }

    public List<ParsedTransition> Parse(List<Transition>? raw, DefinitionsDictionary definitions)
    {
        ArgumentNullException.ThrowIfNull(raw);

        HashSet<string> usedNames = [];

        return [.. raw.Select(transition => ParseTransition(transition, usedNames, definitions))];
    }
}
