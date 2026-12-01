namespace SharedClasses.Responses;

public class ExplanationResponseDto: ResponseDtoBase
{   
    public string Review { get; set; } = string.Empty;

    public List<string> Hints { get; set; } = [];
}
