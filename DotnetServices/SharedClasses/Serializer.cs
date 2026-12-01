using System.Text.Encodings.Web;
using System.Text.Json;
using System.Text.Json.Serialization;
using System.Text.Unicode;

namespace SharedClasses;

public static class Serializer
{
    private static readonly JsonSerializerOptions MultiLine = new()
    {
        WriteIndented = true,
        Encoder = JavaScriptEncoder.Create(UnicodeRanges.Cyrillic, UnicodeRanges.BasicLatin),
        Converters = { new JsonStringEnumConverter() },
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull
    };

    private static readonly JsonSerializerOptions OneLine = new()
    {
        WriteIndented = false,
        Encoder = JavaScriptEncoder.Create(UnicodeRanges.Cyrillic, UnicodeRanges.BasicLatin),
        Converters = { new JsonStringEnumConverter() },
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull
    };

    public static T? Deserialize<T>(string input) where T: class
    {
        return JsonSerializer.Deserialize<T>(input, OneLine);
    }

    public static string SerializeOneLine<T>(T input) where T: class
    {
        return JsonSerializer.Serialize<T>(input, OneLine);
    }

    public static string SerializeManyLines<T>(T input) where T : class
    {
        return JsonSerializer.Serialize<T>(input, MultiLine);
    }
}
