using SharedClasses.ResponseDto.BehaviourModel.Common;
using SharedClasses.ResponseDto.BehaviourModel.Raw;
using System;
using System.Collections.Generic;
using System.Text;

namespace SharedClasses.ResponseDto.BehaviourModel.Parsed;

public class ParsedBehaviourModelDto : ResponseDtoBase
{
    public List<VariableDefinition> Definitions { get; set; } = [];
    public List<ParsedVariableState> InitialStates { get; set; } = [];
    public List<ParsedTransition> Transitions { get; set; } = [];
    public List<ParsedProperty> Properties { get; set; } = [];
}