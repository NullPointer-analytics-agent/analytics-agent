using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

namespace SharedClasses.Responses.BehaviourModel.Parsed;

public class ParsedTransition
{
    public string Name { get; set; } = string.Empty;
    public ParsedExpression? Guard { get; set; }
    public List<ParsedVariableState> Effects { get; set; } = [];
}