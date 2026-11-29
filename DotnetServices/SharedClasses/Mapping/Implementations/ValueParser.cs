using SharedClasses.Mapping.Abstractions;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed;


namespace SharedClasses.Mapping.Implementations;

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
                throw new ArgumentException("Error parsing integer value");
            }

            if (value < definition.IntegerMin || value > definition.IntegerMax)
            {
                throw new ArgumentException("Integer value is ouf of required range");
            }

            container.IntValue = value;
        }
        else if (definition.VariableType == VariableType.Boolean)
        {

            if (!bool.TryParse(rawValue, out bool value))
            {
                throw new ArgumentException("Error parsing boolean value");
            }

            container.BoolValue = value;
        }
        else // Enum
        {
            if (!definition.EnumValues!.Contains(rawValue)) throw new ArgumentException("Enum value does not match any avaliable value");
            container.EnumValue = rawValue;
        }
        return container;
    }

}
