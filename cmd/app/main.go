package main

import (
	"context"
	"os"
	"test_irt/internal/app"
	"test_irt/internal/config"
	"test_irt/pkg/logger"
)

//@title Order Service API
//@version 1.0.0
//@description Test task for Irteya

//@host localhost:8080
//@BasePath /
//@schemes http

//@securityDefinitions.apikey BearerAuth
//@in header
//@name Authorization

func main() {
	cfg := config.MustLoad()
	lg := logger.New()
	if err := app.Run(context.Background(), cfg, lg); err != nil {
		lg.Error("application startup failed",
			"event", "critical_failure",
			"err", err)
		os.Exit(1)
	}
}
