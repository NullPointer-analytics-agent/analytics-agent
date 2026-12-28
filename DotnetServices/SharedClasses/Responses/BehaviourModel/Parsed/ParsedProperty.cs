using SharedClasses.Mapping.Implementations.ExpressionParsing;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

namespace SharedClasses.Responses.BehaviourModel.Parsed;

public class ParsedProperty
{
    public string? SourceText { get; set; }
    public PropertyType PropertyType { get; set; }
    public ParsedExpression? Guard { get; set; }
}