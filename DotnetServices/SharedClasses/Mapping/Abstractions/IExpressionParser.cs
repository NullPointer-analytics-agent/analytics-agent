using SharedClasses.Mapping.Misc;
using SharedClasses.Responses.BehaviourModel.Parsed;
namespace SharedClasses.Mapping.Abstractions;

internal interface IExpressionParser
{
    ParsedExpression? Parse(string? raw, DefinitionsDictionary definitions);
}
