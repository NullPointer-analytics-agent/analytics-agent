using SharedClasses.ResponseDto.BehaviourModel.Common;


namespace SharedClasses.ResponseDto.BehaviourModel.Raw;


public class Property
{
    public PropertyType PropertyType { get; set; }
    public string Guard { get; set; } = string.Empty;
}
