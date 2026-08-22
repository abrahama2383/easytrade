package main

import (
	"context"
	"net/http"

	"dynatrace.com/easytrade/problem-operator/controllers/highcpuusage"
	"dynatrace.com/easytrade/problem-operator/featureflag"
	"dynatrace.com/easytrade/problem-operator/operator"
	"dynatrace.com/easytrade/problem-operator/telemetry"
	"go.opentelemetry.io/contrib/bridges/otelzap"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	otellog "go.opentelemetry.io/otel/log/global"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// Initialize OpenTelemetry (traces + metrics + logs); no-op if OTLP
	// unconfigured. OTEL_* env vars for this operator are set in its Kubernetes
	// manifest (it does not run under compose).
	shutdown, otelErr := telemetry.Setup(context.Background())
	defer func() {
		if shutdown != nil {
			_ = shutdown(context.Background())
		}
	}()
	// Route outbound HTTP (feature-flag-service calls) through OTel.
	http.DefaultClient = &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}

	zapConfig := zap.NewDevelopmentConfig()
	zapConfig.DisableStacktrace = true
	// Tee zap output to the OTel logs pipeline additively (console preserved).
	logger := zap.Must(zapConfig.Build(zap.WrapCore(func(core zapcore.Core) zapcore.Core {
		otelCore := otelzap.NewCore("problem-operator", otelzap.WithLoggerProvider(otellog.GetLoggerProvider()))
		return zapcore.NewTee(core, otelCore)
	}))).Sugar()
	defer logger.Sync()
	if otelErr != nil {
		logger.Warnw("OpenTelemetry setup failed; continuing without it", "error", otelErr)
	}

	flagService := operator.Must(featureflag.NewServiceConnectorFromEnv(logger.Named("Feature flag")))

	operator := operator.Must(operator.NewDefaultConfig(logger.Named("Operator"), flagService)).Build()
	defer operator.Shutdown()

	operator.RegisterController(highcpuusage.NewBrokerController(logger.Named("High CPU Usage | Broker Service")))

	operator.Run(context.Background())
}
