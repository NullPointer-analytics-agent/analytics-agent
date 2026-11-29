using SharedClasses.Abstractions;
using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Mapping.Implementations;


internal class BehaviourModelMapper(
    IVariableStatesParser variableStatesParser,
    IPropertiesParser propertiesParser,
    ITransitionsParser transitionsParser
) : IBehaviourModelMapper
{
    private readonly IVariableStatesParser _variableStatesParser = variableStatesParser;
    private readonly IPropertiesParser _propertiesParser = propertiesParser;
    private readonly ITransitionsParser _transitionsParser = transitionsParser;

    

    public ParsedBehaviourModelDto? Map(BehaviourModelDto? raw)
    {
        ArgumentNullException.ThrowIfNull(raw);

        ParsedBehaviourModelDto result = new();

        DefinitionsDictionary definitionsDictionary = new(raw.Definitions);

        result.Definitions = [.. definitionsDictionary.Values];
        
        result.InitialStates = _variableStatesParser.Parse(raw.InitialStates, definitionsDictionary);

        result.Transitions =  _transitionsParser.Parse(raw.Transitions, definitionsDictionary);

        result.Properties = _propertiesParser.Parse(raw.Properties, definitionsDictionary);

        return result;
    }
}
