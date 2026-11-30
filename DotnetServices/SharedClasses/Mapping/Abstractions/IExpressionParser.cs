using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Parsed.Expressions;
namespace SharedClasses.Mapping.Abstractions;

internal interface IExpressionParser
{
    ParsedExpression? Parse(string? raw, DefinitionsDictionary definitions);
}
