using System.Reflection;
using EasyTrade.BrokerService;
using EasyTrade.BrokerService.Helpers;
using EasyTrade.BrokerService.Helpers.Logging;
using EasyTrade.BrokerService.ProblemPatterns.HighCpuUsage;
using Microsoft.EntityFrameworkCore;
using Microsoft.OpenApi.Models;
using OpenTelemetry;
using OpenTelemetry.Logs;
using OpenTelemetry.Metrics;
using OpenTelemetry.Trace;

var builder = WebApplication.CreateBuilder(args);

// Add services to the container.
builder.Services.AddControllers();

// Default CORS policy allowing every connection
builder.Services.AddCors(services =>
    services.AddDefaultPolicy(policy => policy.AllowAnyHeader().AllowAnyMethod().AllowAnyOrigin())
);

// Learn more about configuring Swagger/OpenAPI at https://aka.ms/aspnetcore/swashbuckle
builder.Services.AddEndpointsApiExplorer();
builder.Services.AddSwaggerGen(options =>
{
    options.SwaggerDoc("v1", new OpenApiInfo { Version = "v1", Title = "EasyTradeBrokerService" });
    // Turn on generating Swagger documentation from comments
    var xmlDocumentation = $"{Assembly.GetExecutingAssembly().GetName().Name}.xml";
    options.IncludeXmlComments(Path.Combine(AppContext.BaseDirectory, xmlDocumentation));
});

// Connect to database
builder.Services.AddDbContext<BrokerDbContext>(options =>
    options.UseSqlServer(builder.Configuration[Constants.MsSqlConnectionString])
);

// Clear default logging providers and and new ones
builder.Logging.ClearProviders();
builder.Logging.AddCustomLogger(options =>
{
    options.SkipString = "EasyTrade.BrokerService.";
    options.MinimumMessageLength = 100;
});

// Add dependency injection group
builder.Services.AddBrokerServiceDependencyGroup();
builder.Services.AddTransient<HighCpuUsageMiddleware>();

// Add HTTP client used to connect to other services
builder.Services.AddHttpClient();

// --- OpenTelemetry (Bluebox): traces + metrics, exported via env-configured OTLP.
// Endpoint/headers/service name/delta temporality all come from OTEL_* env vars.
builder.Services.AddOpenTelemetry()
    .WithTracing(tracing => tracing
        .AddAspNetCoreInstrumentation()
        .AddHttpClientInstrumentation())
    .WithMetrics(metrics => metrics
        .AddAspNetCoreInstrumentation()
        .AddHttpClientInstrumentation()
        .AddRuntimeInstrumentation())
    .UseOtlpExporter();
// OpenTelemetry logs, added additively alongside the existing custom console logger.
builder.Logging.AddOpenTelemetry(otelLog =>
{
    otelLog.IncludeFormattedMessage = true;
    otelLog.IncludeScopes = true;
});

var app = builder.Build();

// Configure the HTTP request pipeline.
if (app.Environment.IsDevelopment())
{
    app.UseDeveloperExceptionPage();

    // Add and configure Swagger
    var proxyPrefix = builder.Configuration[Constants.ProxyPrefix] ?? string.Empty;
    app.UseSwagger(options =>
    {
        if (!string.IsNullOrEmpty(proxyPrefix))
        {
            options.PreSerializeFilters.Add(
                (swagger, request) =>
                {
                    var url = $"{request.Scheme}://{request.Host}/{proxyPrefix}";
                    swagger.Servers = [new() { Url = url }];
                }
            );
        }
    });
    app.UseSwaggerUI(options =>
        options.SwaggerEndpoint("v1/swagger.json", "EasyTradeBrokerService v1")
    );
}

app.UseHttpsRedirection();

app.UseAuthorization();

app.UseMiddleware<HighCpuUsageMiddleware>();

app.MapControllers();

app.Run();
