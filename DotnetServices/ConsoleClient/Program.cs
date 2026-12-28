using SharedClasses.Requests;
using SharedClasses.Responses;
using SharedClasses.Responses.Misc;
using SharedClasses;
using System.Net.Http.Json;
using SharedClasses.Responses.BehaviourModel.Parsed;

string userPrompt = """
Заявка создаётся в статусе «Создана». После согласования заявку можно исполнить. Пользователь может отменить заявку в любой момент до исполнения. Отменённая заявка не должна быть исполнена.
""";

string behaviourModelJson = """
{
  "Definitions": [
    { "VariableName": "RequestStatus", "VariableType": "Enum", "EnumValues": ["Created", "Approved", "Executed", "Cancelled"] }
  ],
  "InitialStates": [
    { "ReferencedVariableName": "RequestStatus", "Value": { "EnumValue": "Created" } }
  ],
  "Transitions": [
    {
      "Name": "ApproveRequest",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Created" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Created" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "RequestStatus" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Created" } } }
      },
      "Effects": [ { "ReferencedVariableName": "RequestStatus", "Value": { "EnumValue": "Approved" } } ]
    },
    {
      "Name": "ExecuteRequest",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Approved" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Approved" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "RequestStatus" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Approved" } } }
      },
      "Effects": [ { "ReferencedVariableName": "RequestStatus", "Value": { "EnumValue": "Executed" } } ]
    },
    {
      "Name": "CancelRequest",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "NotEqual", "Value": { "EnumValue": "Executed" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "NotEqual", "Value": { "EnumValue": "Executed" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "NotEqual", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "RequestStatus" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Executed" } } }
      },
      "Effects": [ { "ReferencedVariableName": "RequestStatus", "Value": { "EnumValue": "Cancelled" } } ]
    }
  ],
  "Properties": [
    {
      "PropertyType": "Invariant",
      "Guard": {
        "TokenListLength": 3,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "NotEqual", "Value": { "EnumValue": "Cancelled" }, "LeftIsVariable": true },
          { "token_type": "operator", "OperatorType": "Or" },
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "NotEqual", "Value": { "EnumValue": "Executed" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "NotEqual", "Value": { "EnumValue": "Cancelled" }, "LeftIsVariable": true },
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "NotEqual", "Value": { "EnumValue": "Executed" }, "LeftIsVariable": true },
          { "token_type": "operator", "OperatorType": "Or" }
        ],
        "TreeRoot": {
          "NodeType": "Or",
          "LeftChild": { "NodeType": "NotEqual", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "RequestStatus" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Cancelled" } } },
          "RightChild": { "NodeType": "NotEqual", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "RequestStatus" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Executed" } } }
        }
      }
    },
    {
      "PropertyType": "Reachable",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Approved" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Approved" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "RequestStatus" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Approved" } } }
      }
    },
    {
      "PropertyType": "Reachable",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Executed" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Executed" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "RequestStatus" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Executed" } } }
      }
    },
    {
      "PropertyType": "Reachable",
      "Guard": {
        "TokenListLength": 1,
        "Infix": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Cancelled" }, "LeftIsVariable": true }
        ],
        "Rpn": [
          { "token_type": "compare_operand", "ReferencedVariableName": "RequestStatus", "OperatorType": "Equal", "Value": { "EnumValue": "Cancelled" }, "LeftIsVariable": true }
        ],
        "TreeRoot": { "NodeType": "Equal", "LeftChild": { "NodeType": "VariableReference", "ReferencedVariableName": "RequestStatus" }, "RightChild": { "NodeType": "ConstantValue", "Value": { "EnumValue": "Cancelled" } } }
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
  "property_id": "P_DeadlockFree",
  "engine": "TLC",
  "counterexample": {
    "steps": [
      { "number": 0, "state": { "RequestStatus": "Created" } },
      { "number": 1, "transition": "ApproveRequest", "state": { "RequestStatus": "Approved" } },
      { "number": 2, "transition": "ExecuteRequest", "state": { "RequestStatus": "Executed" } }
    ]
  }
}
""";

string explanationReview = """
Проверка завершена. Основное бизнес-правило «отменённая заявка не должна быть исполнена» подтверждено: в исследованной модели ни один сценарий не приводит к тому, что заявка одновременно отменена и исполнена. Также подтверждено, что все заявленные статусы достижимы: заявка может быть согласована, исполнена и отменена — то есть описанный жизненный цикл реализуем.

Однако обнаружено нарушение свойства «отсутствие тупиков». Сценарий: 1) заявка создана («Создана»); 2) заявка согласована («Согласована»); 3) заявка исполнена («Исполнена»). После этого заявка попадает в состояние, из которого не предусмотрено ни одного действия: согласование возможно только из «Создана», исполнение — только из «Согласована», а отмена запрещена для исполненной заявки. Формально это тупик: система «замирает» в статусе «Исполнена».

Содержательно это, скорее всего, не ошибка логики, а неполнота требований: не сказано, что должно происходить с исполненной заявкой дальше (архивация, закрытие, повторное открытие) — или что «Исполнена» является допустимым конечным статусом. Обратите внимание: вывод о корректности сделан только для данной конечной модели и не является доказательством корректности реальной системы.
""";

List<string> explanationHints = [
"""
Уточните в требованиях, является ли статус «Исполнена» конечным (терминальным). Если да — свойство «отсутствие тупиков» следует применять только к нетерминальным статусам либо исключить его из проверки.
""",
"""
Если исполненная заявка должна продолжать жизненный цикл, добавьте переход (например, «Закрыть заявку» / «Архивировать») с условием, что статус равен «Исполнена», и эффектом перевода в новый статус.
""",
"""
Проверьте, не требуется ли для исполненной заявки возможность отмены или корректировки (например, «Откат исполнения») — если да, ослабьте условие перехода отмены, разрешив его и для статуса «Исполнена» с переводом в соответствующий статус.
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