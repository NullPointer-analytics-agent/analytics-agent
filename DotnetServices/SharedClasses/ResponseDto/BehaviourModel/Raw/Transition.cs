namespace SharedClasses.ResponseDto.BehaviourModel.Raw;

public class Transition
{
    public string Name { get; set; } = string.Empty;
    public string? Guard { get; set; }
    public List<VariableState> Effects { get; set; } = [];
}
