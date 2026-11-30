using SharedClasses.Responses.BehaviourModel.Common;

namespace SharedClasses.Mapping.Misc;

internal class DefinitionsDictionary: Dictionary<string, VariableDefinition>
{
    public DefinitionsDictionary(List<VariableDefinition>? definitions)
    {
        ArgumentNullException.ThrowIfNull(definitions);

        foreach (VariableDefinition definition in definitions)
        {
            if (!TryAdd(definition.VariableName, definition))
            {
                throw new ArgumentException("Variable name duplicate");
            }
        }
    }
}

