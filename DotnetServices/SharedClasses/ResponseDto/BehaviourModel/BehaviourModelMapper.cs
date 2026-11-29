using SharedClasses.ResponseDto.BehaviourModel.Common;
using SharedClasses.ResponseDto.BehaviourModel.Parsed;
using SharedClasses.ResponseDto.BehaviourModel.Raw;

namespace SharedClasses.ResponseDto.BehaviourModel;

using DefinitionsDictionary = Dictionary<string, VariableDefinition>;

public static class BehaviourModelMapper
{
    private static ValueContainer ParseValue(
        VariableDefinition definition,
        string rawValue
    )
    {
        ValueContainer container = new();
        if (definition.VariableType == VariableType.Integer)
        {

            if (!int.TryParse(rawValue, out int value))
            {
                throw new ArgumentException();
            }

            if (value < definition.IntegerMin || value > definition.IntegerMax)
            {
                throw new ArgumentException();
            }

            container.IntValue = value;
        }
        else if (definition.VariableType == VariableType.Boolean)
        {

            if (!bool.TryParse(rawValue, out bool value))
            {
                throw new ArgumentException();
            }

            container.BoolValue = value;
        }
        else // Enum
        {
            if (!definition.EnumValues!.Contains(rawValue)) throw new ArgumentException();
            container.EnumValue = rawValue;
        }
        return container;
    }


    private static ParsedExpression? ParseExpression(string? raw, DefinitionsDictionary definitions)
    {
        return new();
    }

   


    private static DefinitionsDictionary CreateDefinitionsDictionary(List<VariableDefinition>? definitions)
    {
        DefinitionsDictionary result = new();

        if (definitions == null) throw new ArgumentException();
        foreach (VariableDefinition definition in definitions)
        {
            if (!result.TryAdd(definition.VariableName, definition))
            {
                throw new ArgumentException();
            }
        }

        return result;
    }

    private static List<ParsedVariableState> ParseStates(List<VariableState>? raw, DefinitionsDictionary definitions)
    {
        if (raw == null) throw new ArgumentException();


        ParsedVariableState MapVariableState(VariableState raw)
        {
            definitions.TryGetValue(raw.ReferencedVariableName, out VariableDefinition? definition);

            if(definition == null)
            {
                throw new ArgumentException();
            }

            return new()
            {
                Value = ParseValue(definition, raw.Value),
                ReferencedVariableName = raw.ReferencedVariableName
                
            };
        }


        List<ParsedVariableState> result = new();

        foreach (VariableState state in raw)
        {
            result.Add(MapVariableState(state));
        }

        return result;
    }


    private static List<ParsedTransition> ParseTransitions(List<Transition>? raw, DefinitionsDictionary definitions)
    {
        if (raw == null) throw new ArgumentException();

        HashSet<string> usedNames = new();

        ParsedTransition ParseTransition(Transition raw)
        {
            if(usedNames.Contains(raw.Name)) throw new ArgumentException();

            return new()
            {
                Name = raw.Name,
                Guard = ParseExpression(raw.Guard, definitions),
                Effects = ParseStates(raw.Effects, definitions)
            };
        }

        List<ParsedTransition> result = [];

        foreach(Transition transition in raw)
        {
            result.Add(ParseTransition(transition));
        }

        return result;
    }

    private static List<ParsedProperty> ParseProperties(List<Property>? raw, DefinitionsDictionary definitions)
    {
        if (raw == null) throw new ArgumentException();


        ParsedProperty ParseProperty(Property raw)
        {
            return new()
            {
                PropertyType = raw.PropertyType,
                Guard = ParseExpression(raw.Guard, definitions)
            };
        }

        List<ParsedProperty> result = [];


        foreach (Property property in raw)
        {
            result.Add(ParseProperty(property));
        }

        return result;

    }


    private static List<VariableDefinition> CopyDefinitions(DefinitionsDictionary definitionsDictionary)
    {
        return [.. definitionsDictionary.Values];
    }

    public static ParsedBehaviourModelDto? ParseBehaviourModel(BehaviourModelDto? raw)
    {
        if(raw == null) throw new ArgumentException();

        ParsedBehaviourModelDto result = new();

        DefinitionsDictionary definitionsDictionary = CreateDefinitionsDictionary(raw.Definitions);

        result.Definitions = CopyDefinitions(definitionsDictionary);
        
        result.InitialStates = ParseStates(raw.InitialStates, definitionsDictionary);

        result.Transitions = ParseTransitions(raw.Transitions, definitionsDictionary);

        result.Properties = ParseProperties(raw.Properties, definitionsDictionary);

        return result;
    }
}
