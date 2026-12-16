using SharedClasses.Requests;
using SharedClasses.Responses;
using SharedClasses.Responses.Misc;
using SharedClasses;
using System.Net.Http.Json;
using SharedClasses.Responses.BehaviourModel.Parsed;

string userPrompt = """
Умный вентилятор. Режимы работы: Off, Low, Medium, High. Скорость вращения задаётся целым числом от 0 до 3; есть кнопки «увеличить скорость на 1» и «уменьшить скорость на 1». Есть функция качания (oscillation), которая включается и выключается отдельной кнопкой независимо от режима работы. Кнопки переключения позволяют переходить между режимами по цепочке Off → Low → Medium → High и обратно. Изначально вентилятор выключен (Off), скорость 0, качание выключено. Убедись, что режим High достижим, и что в системе нет тупиковых состояний.

""";

string behaviourModelJson = """
{
  "Definitions": [
    { "VariableName": "MicroWaveState", "VariableType": "Enum", "EnumValues": ["Idle", "Heating"] },
    { "VariableName": "DoorState", "VariableType": "Enum", "EnumValues": ["Open", "Closed"] }
  ],
  "InitialStates": [
    { "ReferencedVariableName": "MicroWaveState", "Value": { "EnumValue": "Idle" } },
    { "ReferencedVariableName": "DoorState", "Value": { "EnumValue": "Closed" } }
  ],
  "Transitions": [
    {
      "Name": "StartHeating",
      "Guard": {
        "TokenListLength": 3,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "MicroWaveState", "OperatorType": "Equal", "Value": { "EnumValue": "Idle" }, "LeftIsVariable": true },
          { "token_type": "operator", "OperatorType": "And" },
          { "token_type": "compare_operand", "ReferencedVariableName": "DoorState", "OperatorType": "Equal", "Value": { "EnumValue": "Closed" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "MicroWaveState", "OperatorType": "Equal", "Value": { "EnumValue": "Idle" }, "LeftIsVariable": true },
          { "token_type": "compare_operand", "ReferencedVariableName": "DoorState", "OperatorType": "Equal", "Value": { "EnumValue": "Closed" }, "LeftIsVariable": true },
          { "token_type": "operator", "OperatorType": "And" }
        ],
        "TreeRoot": {
          "NodeType": "And",
          "LeftChild": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "MicroWaveState" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Idle" } } },
          "RightChild": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "DoorState" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Closed" } } }
        }
      },
      "Effects": [ { "ReferencedVariableName": "MicroWaveState", "Value": { "EnumValue": "Heating" } } ]
    },
    {
      "Name": "StopHeating",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "MicroWaveState", "OperatorType": "Equal", "Value": { "EnumValue": "Heating" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "MicroWaveState", "OperatorType": "Equal", "Value": { "EnumValue": "Heating" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "MicroWaveState" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Heating" } } }
      },
      "Effects": [ { "ReferencedVariableName": "MicroWaveState", "Value": { "EnumValue": "Idle" } } ]
    },
    {
      "Name": "OpenDoor",
      "Guard": null,
      "Effects": [ { "ReferencedVariableName": "DoorState", "Value": { "EnumValue": "Open" } } ]
    },
    {
      "Name": "CloseDoor",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "DoorState", "OperatorType": "Equal", "Value": { "EnumValue": "Open" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "DoorState", "OperatorType": "Equal", "Value": { "EnumValue": "Open" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "DoorState" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Open" } } }
      },
      "Effects": [ { "ReferencedVariableName": "DoorState", "Value": { "EnumValue": "Closed" } } ]
    }
  ],
  "Properties": [
    {
      "PropertyType": "Invariant",
      "Guard": {
        "TokenListLength": 3,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "MicroWaveState", "OperatorType": "NotEqual", "Value": { "EnumValue": "Heating" }, "LeftIsVariable": true },
          { "token_type": "operator", "OperatorType": "Or" },
          { "token_type": "compare_operand", "ReferencedVariableName": "DoorState", "OperatorType": "Equal", "Value": { "EnumValue": "Closed" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "MicroWaveState", "OperatorType": "NotEqual", "Value": { "EnumValue": "Heating" }, "LeftIsVariable": true },
          { "token_type": "compare_operand", "ReferencedVariableName": "DoorState", "OperatorType": "Equal", "Value": { "EnumValue": "Closed" }, "LeftIsVariable": true },
          { "token_type": "operator", "OperatorType": "Or" }
        ],
        "TreeRoot": {
          "NodeType": "Or",
          "LeftChild": { "NodeType": "NotEqual", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "MicroWaveState" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Heating" } } },
          "RightChild": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "DoorState" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Closed" } } }
        }
      }
    },
    {
      "PropertyType": "Reachable",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "MicroWaveState", "OperatorType": "Equal", "Value": { "EnumValue": "Heating" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "MicroWaveState", "OperatorType": "Equal", "Value": { "EnumValue": "Heating" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "MicroWaveState" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Heating" } } }
      }
    },
    {
      "PropertyType": "DeadlockFree"
    }
  ]
}
""";

string modelCheckerResult = """
{
  "status": "PROPERTY_VIOLATED",
  "property_id": "P_Invariant_HeatingImpliesClosed",
  "engine": "TLC",
  "counterexample": {
    "steps": [
      { "number": 0, "state": { "MicroWaveState": "Idle", "DoorState": "Closed" } },
      { "number": 1, "transition": "StartHeating", "state": { "MicroWaveState": "Heating", "DoorState": "Closed" } },
      { "number": 2, "transition": "OpenDoor", "state": { "MicroWaveState": "Heating", "DoorState": "Open" } }
    ]
  }
}
""";

string explanationReview = """
Обнаружено нарушение правила безопасности: дверца микроволновки была открыта во время нагрева.

Сценарий нарушения:
1. Исходное состояние: микроволновка не работает (Idle), дверца закрыта (Closed).
2. Запуск нагрева (StartHeating): дверца закрыта, микроволновка переходит в режим нагрева (Heating). Это допустимо — требование «нагревать только при закрытой дверце» выполнено.
3. Открытие дверцы (OpenDoor): дверца открывается, хотя микроволновка продолжает нагревать. Получается запрещённая комбинация: нагрев + открытая дверца.

Причина в том, что переход открытия дверцы в модели не имеет условия срабатывания (guard): он срабатывает всегда, независимо от режима микроволновки. Правило «дверцу можно открыть в любой момент» из требований реализовано буквально и вступает в конфликт с требованием безопасности «микроволновка может нагревать только при закрытой дверце».
""";

List<string> explanationHints = [
"""
Добавьте в условие (guard) перехода 'OpenDoor' проверку, что переменная 'MicroWaveState' равна 'Idle' — то есть дверцу можно открыть только когда микроволновка не нагревает.
""",
"""
ИЛИ в эффект перехода 'OpenDoor' добавьте сброс режима нагрева: 'MicroWaveState = Idle' — тогда открытие дверцы автоматически остановит нагрев, что соответствует физическому поведению микроволновки.
""",
"""
Уточните требования: фраза «дверцу можно открыть в любой момент» противоречит правилу безопасности. Явно укажите, что дверцу нельзя открыть во время нагрева, либо что открытие дверцы прерывает нагрев.
"""
];

GenerateModelRequestDto generateRequest = new()
{
    Prompt = userPrompt
};

ExplanationRequestDto explainRequest = new()
{
    UserPrompt = userPrompt,
    BehaviourModel = Serializer.Deserialize<ParsedBehaviourModelDto>(behaviourModelJson) ?? throw new ArgumentNullException("Cannot deserialize behaviour model"),
    ModelCheckerResult = modelCheckerResult
};

FixUserPrpmptRequest fixRequest = new()
{
    UserPrompt = userPrompt,
    Review = explanationReview,
    Hints = explanationHints
};

using HttpRequestMessage generateHttpRequest = new()
{
    Method = HttpMethod.Post,
    RequestUri = new Uri("http://localhost:5155/api/chat/generate"),
    Content = JsonContent.Create(generateRequest)
};

using HttpRequestMessage explainHttpRequest = new()
{
    Method = HttpMethod.Post,
    RequestUri = new Uri("http://localhost:5155/api/chat/explain"),
    Content = JsonContent.Create(explainRequest)
};

using HttpRequestMessage fixHttpRequest = new()
{
    Method = HttpMethod.Post,
    RequestUri = new Uri("http://localhost:5155/api/chat/fix"),
    Content = JsonContent.Create(fixRequest)
};

using HttpClient client = new();


Console.Write("Enter mode (g/e/f): ");

string input = Console.ReadLine() ?? "g";


HttpRequestMessage httpRequest = input switch
{
    "e" => explainHttpRequest,
    "f" => fixHttpRequest,
    _ => generateHttpRequest
};



using HttpResponseMessage response = await client.SendAsync(
    httpRequest,
    HttpCompletionOption.ResponseHeadersRead
);



using Stream stream = await response.Content.ReadAsStreamAsync();

using StreamReader reader = new(stream);

while (true)
{
    string? line = await reader.ReadLineAsync();
    if (line == null) break;

    ResponseDtoBase? responsePart = Serializer.Deserialize<ResponseDtoBase>(line);

    if (responsePart is MessageDto chunk && chunk.MessageType == MessageType.ChunkRecieved)
    {
        Console.Write(chunk.Message);
    }
    else
    {
        if (responsePart == null)
        {
            Console.WriteLine("response part is null");
            continue;
        }
        Console.WriteLine(Serializer.SerializeManyLines(responsePart));
    }
}