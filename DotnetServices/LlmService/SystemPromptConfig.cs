namespace LlmService;

public class SystemPromptConfig
{
    public string PromptText { get; init; } = string.Empty;
    public float Temperature { get; init; } = 0.5f;
}


public class RawSystemPromptConfig
{
    public string PromptTextPath { get; set; } = string.Empty;
    public float Temperature { get; set; } = 0.5f;
}


public static class ApplicationBuilderExtensions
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
                var fullPath = Path.Combine(AppContext.BaseDirectory, keyValuePair.Value.PromptTextPath);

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