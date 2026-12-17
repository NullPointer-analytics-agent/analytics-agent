namespace LlmService.Exceptions;

public class PromptInvalidException(string message) : Exception(message); 
public class LlmConnectionErrorException(string message) : Exception(message);
