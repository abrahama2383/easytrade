package main

import (
	"context"
	"os"

	"dynatrace.com/easytrade/pricing-service/services"
	"dynatrace.com/easytrade/pricing-service/telemetry"
	"dynatrace.com/easytrade/pricing-service/utils"
	log "github.com/sirupsen/logrus"
)

func init() {
	if _, ok := os.LookupEnv(utils.GinMode); !ok {
		utils.LoadLocalEnv()
	}

	utils.CheckEnv()
	services.ConnectToDB()
}

//	@title			Pricing service API
//	@version		1.0
//	@description	This service provides information about the prices of instruments being handled by easyTrade.
//	@termsOfService	http://swagger.io/terms/

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

// @schemes	http
func main() {
	// Initialize OpenTelemetry (traces + metrics + logs). Config comes from
	// OTEL_* env vars; a no-op when OTLP is not configured.
	shutdown, err := telemetry.Setup(context.Background())
	if err != nil {
		log.WithError(err).Warn("OpenTelemetry setup failed; continuing without it")
	}
	defer func() {
		if shutdown != nil {
			_ = shutdown(context.Background())
		}
	}()

	router := CreateRouter()
	router.Run()
}
