using System.Text.Json.Serialization;

namespace SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

public enum LogicOperatorType { And, Or, Not, LeftBracket, RightBracket }
public class LogicOperator : Token
{
    public LogicOperator() { }
    public LogicOperator(LogicOperatorType operatorType)
    {
        OperatorType = operatorType;
    }

    public LogicOperatorType OperatorType { get; set; }

    [JsonIgnore] public int Priority => OperatorType switch
    {
        LogicOperatorType.Or => 1,
        LogicOperatorType.And => 2,
        LogicOperatorType.Not => 3,
        LogicOperatorType.LeftBracket or LogicOperatorType.RightBracket => 4,
        _ => throw new ArgumentException("Invalid operator type")
    };

    [JsonIgnore] public bool IsLeftAssociative => OperatorType switch
    {
        LogicOperatorType.Not or LogicOperatorType.LeftBracket or LogicOperatorType.RightBracket => false,
        LogicOperatorType.And or LogicOperatorType.Or => true,
        _ => throw new ArgumentException("Invalid operator type")
    };

    [JsonIgnore] public bool IsUnaryOperator => OperatorType == LogicOperatorType.Not;
    [JsonIgnore] public bool IsLeftBracket => OperatorType == LogicOperatorType.LeftBracket;
    [JsonIgnore] public bool IsRightBracket => OperatorType == LogicOperatorType.RightBracket;
    [JsonIgnore] public bool IsLogicOperator => !IsLeftBracket && !IsRightBracket;
}
