using Microsoft.Extensions.DependencyInjection;
using SharedClasses.Abstractions;
using SharedClasses.Mapping.Abstractions;
using SharedClasses.Mapping.Implementations;
using SharedClasses.Mapping.Implementations.ExpressionParsing;

namespace SharedClasses.DependencyInjection;

public static class MappingInjection
{
    public static IServiceCollection AddModelMapping(this IServiceCollection services)
    {
        services.AddSingleton<IValueParser, ValueParser>();

        services.AddSingleton<IVariableStatesParser, VariableStatesParser>(); // IValueParser
        services.AddSingleton<IExpressionParser, ExpressionParser>(); // IValueParser

        services.AddSingleton<IPropertiesParser, PropertiesParser>(); // IExpressionParser
        services.AddSingleton<ITransitionsParser, TransitionsParser>(); // IExpressionParser IVariableStatesParser

        services.AddSingleton<IBehaviourModelMapper, BehaviourModelMapper>(); // IVariableStatesParser variableStatesParser, IPropertiesParser, ITransitionsParser

        return services;
    }
}
