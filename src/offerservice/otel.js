// OpenTelemetry (Bluebox) bootstrap for offerservice.
//
// Loaded via `node --require ./otel.js ./dist/src/app.js` so instrumentation is
// registered before the application code runs. All export configuration
// (endpoint, headers, service name, resource attributes) is read from the
// OTEL_* environment variables set in compose.yaml (x-otel-common) / the
// deployment manifest — nothing is hardcoded here.
//
// Signals: traces + metrics + logs.
//  - Traces/metrics: HTTP + Express + other auto-instrumentations.
//  - Logs: the winston auto-instrumentation bridges the app's existing winston
//    logger to the OTel Logs SDK additively (it also stamps trace_id/span_id);
//    the console/file output and format are left unchanged.

const { NodeSDK } = require("@opentelemetry/sdk-node")
const {
    getNodeAutoInstrumentations,
} = require("@opentelemetry/auto-instrumentations-node")
const { OTLPTraceExporter } = require("@opentelemetry/exporter-trace-otlp-http")
const {
    OTLPMetricExporter,
} = require("@opentelemetry/exporter-metrics-otlp-http")
const { OTLPLogExporter } = require("@opentelemetry/exporter-logs-otlp-http")
const {
    PeriodicExportingMetricReader,
    AggregationTemporality,
} = require("@opentelemetry/sdk-metrics")
const { BatchLogRecordProcessor } = require("@opentelemetry/sdk-logs")

const sdk = new NodeSDK({
    traceExporter: new OTLPTraceExporter(),
    metricReader: new PeriodicExportingMetricReader({
        // Bluebox/Dynatrace direct OTLP ingest requires delta temporality.
        exporter: new OTLPMetricExporter({
            temporalityPreference: AggregationTemporality.DELTA,
        }),
    }),
    logRecordProcessors: [new BatchLogRecordProcessor(new OTLPLogExporter())],
    instrumentations: [getNodeAutoInstrumentations()],
})

sdk.start()

// Flush telemetry on shutdown so the last spans/metrics/logs are not lost.
const shutdown = () =>
    sdk
        .shutdown()
        .catch((err) => console.error("OpenTelemetry shutdown error", err))
        .finally(() => process.exit(0))

process.on("SIGTERM", shutdown)
process.on("SIGINT", shutdown)
