using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;
using SharedClasses.Responses.Misc;
using System.Text.Json.Serialization;
namespace SharedClasses.Responses;

[JsonPolymorphic(TypeDiscriminatorPropertyName = "type")]
[JsonDerivedType(typeof(BehaviourModelDto), "behaviour_model_dto")]
[JsonDerivedType(typeof(MessageDto), "message_dto")]
[JsonDerivedType(typeof(ParsedBehaviourModelDto), "parsed_behaviour_model_dto")]
[JsonDerivedType(typeof(ExplanationResponseDto), "explanation_response_dto")]
[JsonDerivedType(typeof(FixedPromptResponseDto), "fixed_prompt_dto")]
public abstract class ResponseDtoBase;