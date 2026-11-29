using Microsoft.Extensions.DependencyInjection;
using SharedClasses.Abstractions;
using SharedClasses.Responses.BehaviourModel.Mapping.Abstractions;
using SharedClasses.Responses.BehaviourModel.Mapping.Implementations;

namespace SharedClasses;

public static class MappingInjection
{
    public static IServiceCollection AddModelMapping(this IServiceCollection services)
    {
        services.AddSingleton<IValueParser, ValueParser>();

        services.AddSingleton<IVariableStatesParser, VariabvleStatesParser>(); // IValueParser
        services.AddSingleton<IExpressionParser, ExpressionParser>(); // IValueParser

        services.AddSingleton<IPropertiesParser, PropertiesParser>(); // IExpressionParser
        services.AddSingleton<ITransitionsParser, TransitionsParser>(); // IExpressionParser IVariableStatesParser

        services.AddSingleton<IBehaviourModelMapper, BehaviourModelMapper>(); // IVariableStatesParser variableStatesParser, IPropertiesParser, ITransitionsParser

        return services;
    }
}
