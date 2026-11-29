using System.Text.Json.Serialization;

namespace SharedClasses.Responses.BehaviourModel.Parsed.Expressions;


[JsonPolymorphic(TypeDiscriminatorPropertyName = "token_type")]
[JsonDerivedType(typeof(Operator), "operator")]
[JsonDerivedType(typeof(Compare), "compare_operand")]
public abstract class Token;