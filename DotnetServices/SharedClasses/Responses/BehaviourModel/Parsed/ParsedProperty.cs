using SharedClasses.Responses.BehaviourModel.Common;

namespace SharedClasses.Responses.BehaviourModel.Parsed;

public class ParsedProperty
{
    public PropertyType PropertyType { get; set; }
    public ParsedExpression? Guard { get; set; }
}