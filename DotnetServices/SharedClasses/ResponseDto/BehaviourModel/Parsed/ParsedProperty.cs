using SharedClasses.ResponseDto.BehaviourModel.Common;

namespace SharedClasses.ResponseDto.BehaviourModel.Parsed;

public class ParsedProperty
{
    public PropertyType PropertyType { get; set; }
    public ParsedExpression Guard { get; set; } = null!;
}