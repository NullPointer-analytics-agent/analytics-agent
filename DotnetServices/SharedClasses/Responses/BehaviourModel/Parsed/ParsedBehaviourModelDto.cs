using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Raw;
using System;
using System.Collections.Generic;
using System.Text;

namespace SharedClasses.Responses.BehaviourModel.Parsed;

public class ParsedBehaviourModelDto : ResponseDtoBase
{
    public List<TerminalState> TerminalStates { get; set; } = [];
    public List<VariableDefinition> Definitions { get; set; } = [];
    public List<ParsedVariableState> InitialStates { get; set; } = [];
    public List<ParsedTransition> Transitions { get; set; } = [];
    public List<ParsedProperty> Properties { get; set; } = [];
}