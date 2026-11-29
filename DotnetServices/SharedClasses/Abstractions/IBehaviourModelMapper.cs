using SharedClasses.Responses.BehaviourModel.Parsed;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace SharedClasses.Abstractions;

public interface IBehaviourModelMapper
{
    ParsedBehaviourModelDto? Map(BehaviourModelDto? raw);
}
