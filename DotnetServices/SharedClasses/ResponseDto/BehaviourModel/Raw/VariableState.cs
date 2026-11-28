namespace SharedClasses.ResponseDto.BehaviourModel.Raw;


public class VariableState
{
    public string ReferencedVariableName { get; set; } = string.Empty;
    public string Value { get; set; } = string.Empty;


    //todo
    //public ParsedVariableState ToParsed(VariableDefinition definition)
    //{
    //    ParsedVariableState parsed = new();
    //    VariableType type = definition.VariableType;
    //    if(type == VariableType.Integer)
    //    {
    //        int parsedResult;
    //        bool isSuccess = int.TryParse(Value, out parsedResult);

    //        if (!isSuccess)
    //        {

    //        }

    //        if(parsedResult > definition.IntegerMax || parsedResult < definition.IntegerMin)
    //        {

    //        }


    //        parsed.IntValue = parsedResult;

    //    }
    //    else if(type == VariableType.Boolean)
    //    {
    //        bool parsedResult;
    //        bool isSuccess = bool.TryParse(Value, out parsedResult);

    //        if (!isSuccess)
    //        {

    //        }


    //        parsed.BoolValue = parsedResult;
    //    }
    //    else
    //    {
    //        if (!definition.EnumValues!.Contains(Value))
    //        {

    //        }
    //        parsed.EnumValue = Value;
    //    }
    //    return parsed;
    //}
}

