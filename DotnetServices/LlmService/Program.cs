using LlmService;
using LlmService.Exceptions;
using LlmService.DependencyInjection;
using Microsoft.SemanticKernel;
using SharedClasses.DependencyInjection;
using System.Text.Json.Serialization;


WebApplicationBuilder builder = WebApplication.CreateBuilder();

builder.Services.ConfigureHttpJsonOptions(options =>
{
    options.SerializerOptions.Converters.Add(new JsonStringEnumConverter());
});

builder.Services.AddSystemPromtsConfigs(builder.Configuration);

builder.Services.AddSingleton<IPromptHandler, PromptHandler>();
builder.Services.AddTransient<ExceptionMiddleware>();
builder.Services.AddModelMapping();

string maiApiUrl = builder.Configuration["LlmSettings:MaiApiUrl"] ?? "https://api-ai.mai.ru/v1";
string maiApiKey = builder.Configuration["LlmSettings:MaiApiKey"] ?? "none";
string maiModelName = builder.Configuration["LlmSettings:MaiModelName"] ?? "deepseek-v4.1-flash";

Console.WriteLine($"[DEBUG] URL={maiApiUrl}, Model={maiModelName}, KeyLen={maiApiKey.Length}");

HttpClientHandler handler = new()
{
    ServerCertificateCustomValidationCallback =
        HttpClientHandler.DangerousAcceptAnyServerCertificateValidator
};

HttpClient httpClient = new(handler)
{
    BaseAddress = new Uri(maiApiUrl.TrimEnd('/') + "/"),
    Timeout = TimeSpan.FromMinutes(5)
};

builder.Services.AddKernel().AddOpenAIChatCompletion(
    modelId: maiModelName,
    apiKey: maiApiKey,
    httpClient: httpClient
);

builder.Services.AddCors(options =>
{
    options.AddDefaultPolicy(policy =>
    {
        policy.AllowAnyOrigin().AllowAnyMethod().AllowAnyHeader();
    });
});


WebApplication app = builder.Build();

app.UseCors();
app.UseMiddleware<ExceptionMiddleware>();
app.MapLlmChatEndpoints();

app.Run();