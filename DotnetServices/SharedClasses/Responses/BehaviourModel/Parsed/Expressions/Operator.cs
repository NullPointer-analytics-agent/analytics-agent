using System.Text.Json.Serialization;

namespace SharedClasses.Responses.BehaviourModel.Parsed.Expressions;

public enum OperatorType { And, Or, Not, LeftBracket, RightBracket }
public class Operator : Token
{
    public Operator() { }
    public Operator(OperatorType operatorType)
    {
        OperatorType = operatorType;
    }

    public OperatorType OperatorType { get; set; }

    public int SomeInt = 15;

    [JsonIgnore]  public int Priority => OperatorType switch
    {
        OperatorType.Or => 1,
        OperatorType.And => 2,
        OperatorType.Not => 3,
        OperatorType.LeftBracket or OperatorType.RightBracket => 4,
        _ => throw new ArgumentException("Invalid operator type")
    };

    [JsonIgnore] public bool IsLeftAssociative => OperatorType switch
    {
        OperatorType.Not or OperatorType.LeftBracket or OperatorType.RightBracket => false,
        OperatorType.And or OperatorType.Or => true,
        _ => throw new ArgumentException("Invalid operator type")
    };



    [JsonIgnore] public bool IsUnaryOperator => OperatorType == OperatorType.Not;
    [JsonIgnore] public bool IsLeftBracket => OperatorType == OperatorType.LeftBracket;
    [JsonIgnore] public bool IsRightBracket => OperatorType == OperatorType.RightBracket;
    [JsonIgnore] public bool IsLogicOperator => !IsLeftBracket && !IsRightBracket;
}
