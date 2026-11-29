using SharedClasses.Responses.BehaviourModel.Mapping;
using SharedClasses.Responses.BehaviourModel.Parsed;
using System;
using System.Collections.Generic;
using System.Text;

namespace SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;

internal interface IExpressionParser
{
    ParsedExpression? Parse(string? raw, DefinitionsDictionary definitions);
}
