using System.Text.RegularExpressions;
using SharedClasses.Exceptions;
using SharedClasses.Responses.BehaviourModel.Common;
using SharedClasses.Responses.BehaviourModel.Raw;

namespace LlmService;

internal static class ModelEvidence
{
    private const string Rule = @"\b(инвариант|запре[щт]|запрет|нельзя|недопустим|долж|обязан|обязател|никогда|всегда|только|не может|не могут|не допуска|правило|невозмож|invariant|forbidden|must|never|always|cannot|only if)";
    private const string End = @"\b(финал|закончен|заверш[её]н|завершает|конечн|конец|терминальн|окончание|final|terminal|finished|completed|ends?\b)";

    private static bool Supported(string text, string? quote, string pattern)
    {
        if (string.IsNullOrWhiteSpace(quote)) return false;
        string normalized = Regex.Replace(quote.Trim(), @"\s+", " ");
        return text.Contains(normalized, StringComparison.OrdinalIgnoreCase)
            && Regex.IsMatch(normalized, pattern, RegexOptions.IgnoreCase | RegexOptions.CultureInvariant);
    }

    public static void Validate(BehaviourModelDto model, string prompt)
    {
        string text = Regex.Replace(prompt, @"\s+", " ");
        foreach (var property in model.Properties ?? [])
        {
            if (property.PropertyType is PropertyType.Invariant or PropertyType.ForbiddenState
                && !Supported(text, property.SourceText, Rule))
                throw new ModelInvalidException("Не удалось подтвердить ограничение цитатой из требований.");
        }
        model.TerminalStates ??= [];
        foreach (var terminal in model.TerminalStates)
        {
            if (terminal is null || !Supported(text, terminal.SourceText, End)
                || model.Definitions?.Any(v => v.VariableType == VariableType.Enum
                    && v.VariableName == terminal.VariableName
                    && v.EnumValues?.Contains(terminal.EnumValue) == true) != true)
                throw new ModelInvalidException("Не удалось подтвердить конечное состояние процесса.");
        }
    }
}
