package logger

import (
	"os"
	"sync"

	"go.opentelemetry.io/contrib/bridges/otelzap"
	otellog "go.opentelemetry.io/otel/log/global"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/term"
)

var (
	logger *zap.Logger
	once   sync.Once
)

func Get() *zap.Logger {
	once.Do(func() {
		config := zap.NewProductionConfig()
		if term.IsTerminal(int(os.Stdout.Fd())) {
			config = zap.NewDevelopmentConfig()
		}
		config.DisableStacktrace = true

		// Tee zap output to the OTel logs pipeline additively; the existing
		// console output is preserved. No-op until a logger provider is set.
		logger = zap.Must(config.Build(zap.WrapCore(func(core zapcore.Core) zapcore.Core {
			otelCore := otelzap.NewCore("aggregator-service", otelzap.WithLoggerProvider(otellog.GetLoggerProvider()))
			return zapcore.NewTee(core, otelCore)
		})))
	})
	return logger
}

func GetSugar() *zap.SugaredLogger {
	return Get().Sugar()
}
