using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed;

namespace SharedClasses.Mapping.Abstractions;

internal interface IValueParser
{
    ValueContainer Parse(VariableDefinition definition, string rawValue);
}
