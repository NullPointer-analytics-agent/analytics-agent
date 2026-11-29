using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Mapping.Implementations;

internal class VariabvleStatesParser(IValueParser valueParser) : IVariableStatesParser
{
    private readonly IValueParser _valueParser = valueParser;

    private ParsedVariableState MapVariableState(VariableState raw, DefinitionsDictionary definitions)
    {
        definitions.TryGetValue(raw.ReferencedVariableName, out VariableDefinition? definition);

        ArgumentNullException.ThrowIfNull(definition);

        return new()
        {
            Value = _valueParser.Parse(definition, raw.Value),
            ReferencedVariableName = raw.ReferencedVariableName
        };
    }

    public List<ParsedVariableState> Parse(List<VariableState>? raw, DefinitionsDictionary definitions)
    {
        ArgumentNullException.ThrowIfNull(raw);

        return raw.Select(state => MapVariableState(state, definitions)).ToList();
    }
}
