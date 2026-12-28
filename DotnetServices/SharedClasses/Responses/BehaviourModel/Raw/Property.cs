using SharedClasses.Responses.BehaviourModel.Common;


namespace SharedClasses.Responses.BehaviourModel.Raw;


public class Property
{
    public string? SourceText { get; set; }
    public PropertyType PropertyType { get; set; }
    public string Guard { get; set; } = string.Empty;
}
