using SharedClasses.Responses.BehaviourModel.Common;
using System.Text.Json;


namespace SharedClasses.Responses.BehaviourModel.Raw;

public record TerminalState(string VariableName, string EnumValue, string SourceText);

public class BehaviourModelDto: ResponseDtoBase
{
    public bool IsValidPrompt { get; set; }
    public string? ReasonIfInvalid { get; set; }

    public List<TerminalState> TerminalStates { get; set; } = [];
    public List<VariableDefinition>? Definitions { get; set; }
    public List<VariableState>? InitialStates { get; set; }
    public List<Transition>? Transitions { get; set; }
    public List<Property>? Properties { get; set; }
}
