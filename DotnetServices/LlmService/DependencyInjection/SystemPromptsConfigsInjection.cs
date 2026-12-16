namespace LlmService.DependencyInjection;

public static class SystemPromptsConfigsInjection
{
    public static IServiceCollection AddSystemPromtsConfigs(this IServiceCollection services, IConfiguration configuration)
    {
        IConfigurationSection promptConfigsSection = configuration.GetSection("SystemPromptsConfigs");

        if (!promptConfigsSection.Exists())
        {
            throw new ArgumentException("SystemPromptConfigs section is not found");
        }

        var rawConfigs = (
            promptConfigsSection.Get<Dictionary<string, RawSystemPromptConfig>>() ??
            throw new ArgumentException("Failed to get prompt configs")
        );

        Dictionary<string, SystemPromptConfig> promptsConfigs = rawConfigs.ToDictionary(
            keyValuePair => keyValuePair.Key,
            keyValuePair =>
            {
                string fullPath = Path.Combine(AppContext.BaseDirectory, keyValuePair.Value.PromptTextPath);

                if (!File.Exists(fullPath))
                {
                    throw new FileNotFoundException($"Prompt file not found at path: {fullPath}", fullPath);
                }

                return new SystemPromptConfig
                {
                    PromptText = File.ReadAllText(fullPath),
                    Temperature = keyValuePair.Value.Temperature
                };
            }
        );

        SystemPromptsConfigsManager configsManager = new(promptsConfigs);

        services.AddSingleton<ISystemPromptsConfigsManager>(new SystemPromptsConfigsManager(promptsConfigs));

        return services;
    }
}
