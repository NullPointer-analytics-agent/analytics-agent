using SharedClasses.Abstractions;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Responses.BehaviourModel.Mapping.Implementations;


internal class BehaviourModelMapper(
    IVariableStatesParser variableStatesParser,
    IPropertiesParser propertiesParser,
    ITransitionsParser transitionsParser
) : IBehaviourModelMapper
{
    private readonly IVariableStatesParser _variableStatesParser = variableStatesParser;
    private readonly IPropertiesParser _propertiesParser = propertiesParser;
    private readonly ITransitionsParser _transitionsParser = transitionsParser;

    private static DefinitionsDictionary CreateDefinitionsDictionary(List<VariableDefinition>? definitions)
    {
        ArgumentNullException.ThrowIfNull(definitions);

        DefinitionsDictionary result = new();

        foreach (VariableDefinition definition in definitions)
        {
            if (!result.TryAdd(definition.VariableName, definition))
            {
                throw new ArgumentException("Variable name duplicate");
            }
        }

        return result;
    }

    public ParsedBehaviourModelDto? Map(BehaviourModelDto? raw)
    {
        if(raw == null) throw new ArgumentException();

        ParsedBehaviourModelDto result = new();

        DefinitionsDictionary definitionsDictionary = CreateDefinitionsDictionary(raw.Definitions);

        result.Definitions = [.. definitionsDictionary.Values];
        
        result.InitialStates = _variableStatesParser.Parse(raw.InitialStates, definitionsDictionary);

        result.Transitions =  _transitionsParser.Parse(raw.Transitions, definitionsDictionary);

        result.Properties = _propertiesParser.Parse(raw.Properties, definitionsDictionary);

        return result;
    }
}
