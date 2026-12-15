namespace SharedClasses.Requests;

public class FixUserPrpmptRequest
{
    public string UserPrompt { get; set; } = string.Empty;

    public string Review { get; set; } = string.Empty;

    public List<string> Hints { get; set; } = [];

}
