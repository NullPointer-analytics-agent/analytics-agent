using Microsoft.SemanticKernel.ChatCompletion;

namespace LlmService;

public class SystemPromptsConfigsManager(Dictionary<string, SystemPromptConfig> dictionary): ISystemPromptsConfigsManager
{
    private readonly Dictionary<string, SystemPromptConfig> _dictionary = dictionary;

    public SystemPromptConfig GetByName(string name)
    {
        try
        {
            return _dictionary[name];
        }
        catch (KeyNotFoundException)
        {
            throw new KeyNotFoundException($"Cannot find prompt config with name {name}");
        }
    }
}

public interface ISystemPromptsConfigsManager
{
    public SystemPromptConfig GetByName(string name);
}