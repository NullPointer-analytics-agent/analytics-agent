using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;
using SharedClasses.Exceptions;

namespace SharedClasses.Mapping.Implementations;

internal class VariableStatesParser(IValueParser valueParser) : IVariableStatesParser
{
    private readonly IValueParser _valueParser = valueParser;

    private ParsedVariableState MapVariableState(VariableState raw, DefinitionsDictionary definitions)
    {
        definitions.TryGetValue(raw.ReferencedVariableName, out VariableDefinition? definition);

        if(definition == null)
        {
            throw new ModelInvalidException("Reference to undefined variable");
        }

        return new()
        {
            Value = _valueParser.Parse(definition, raw.Value),
            ReferencedVariableName = raw.ReferencedVariableName
        };
    }

    public List<ParsedVariableState> Parse(List<VariableState>? raw, DefinitionsDictionary definitions)
    {
        if(raw == null)
        {
            throw new ModelInvalidException("Variable state list is null");
        }

        return [.. raw.Select(state => MapVariableState(state, definitions))];
    }
}
