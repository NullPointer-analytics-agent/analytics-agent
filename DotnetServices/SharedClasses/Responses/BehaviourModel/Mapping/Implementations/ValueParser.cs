using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;
using SharedClasses.Responses.BehaviourModel.Parsed;


namespace SharedClasses.Responses.BehaviourModel.Mapping.Implementations;

public class ValueParser: IValueParser
{
    public ValueContainer Parse(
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

}
