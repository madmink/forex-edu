package main

import (
	"context"
	"flag"
	"forex-edu/app/controller"
	"forex-edu/app/controller/handler"
	"forex-edu/app/repository"
	"forex-edu/app/service"
	"forex-edu/config"
	"forex-edu/log"
	syslog "log"
	"os"
	"os/signal"
	"time"

	"github.com/newrelic/go-agent/v3/newrelic"
)

func main() {
	var env string
	flag.StringVar(&env, "env", env, "environment level")
	flag.Parse()

	cfg, err := config.ReadConfig(env)
	if err != nil {
		syslog.Fatalf("Error loading config (%v): %v\n", env, err)
	}

	// =========================
	// New Relic Init
	// =========================
	var nrApp *newrelic.Application
	if cfg.NewRelicCfg.Name != "" && cfg.NewRelicCfg.LicenseKey != "" {
		app, nErr := newrelic.NewApplication(
			newrelic.ConfigAppName(cfg.NewRelicCfg.Name),
			newrelic.ConfigLicense(cfg.NewRelicCfg.LicenseKey),
			newrelic.ConfigDistributedTracerEnabled(true),
			newrelic.ConfigFromEnvironment(),
		)
		if nErr != nil {
			syslog.Printf("New Relic init failed: %v (continuing without NR)\n", nErr)
		} else {
			_ = app.WaitForConnection(5 * time.Second)
			nrApp = app
			defer nrApp.Shutdown(10 * time.Second)
		}
	}

	// =========================
	// Logging Init
	// =========================
	apiKey := cfg.NewRelicCfg.IngestKey
	if apiKey == "" {
		apiKey = cfg.NewRelicCfg.LicenseKey
	}

	logsCfg := &log.LogsExportConfig{
		Endpoint: nrLogsEndpoint(cfg.NewRelicCfg.Region),
		APIKey:   apiKey,
		Timeout:  3 * time.Second,
	}

	log.InitLog(nrApp, logsCfg)

	// =========================
	// Monitoring Init
	// =========================
	config.InitializeProfiler(cfg)

	// =========================
	// DB Init
	// =========================
	database, err := config.InitDBConnection(cfg)
	if err != nil {
		log.Logging.Error.Fatalf("Error connecting to DB: %v\n", err)
	}

	// =========================
	// Google OAuth Config
	// =========================
	googleOAuthConfig := config.NewGoogleOAuthConfig(cfg)

	// =========================
	// Repository
	// =========================
	userRepository := repository.NewUserRepository(
		cfg.Database["forex_edu_database"],
		database["forex_edu_database"],
	)

	// =========================
	// Service
	// =========================
	userService := service.NewUserServiceImpl(
		cfg,
		googleOAuthConfig,
		userRepository,
	)

	// =========================
	// Handler
	// =========================
	userHandler := handler.NewUserHandler(
		userService,
	)

	// ============================================================
	// Controller Init
	// ============================================================
	rest := controller.NewController(
		userHandler,
		cfg,
	).StartRoute(nrApp)

	// ============================================================
	// Startup Log
	// ============================================================
	log.Logging.Access.Infof(
		"Application is running, Port : %v",
		cfg.Port.Service,
	)

	// ============================================================
	// Graceful Shutdown
	// ============================================================
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		os.Interrupt,
	)

	<-quit

	log.Logging.Access.Infof(
		"Shutdown Application ...",
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer func() {
		cancel()

		err := database["forex_edu_database"].Close()
		if err != nil {
			return
		}
	}()

	if err := rest.Shutdown(ctx); err != nil {

		log.Logging.Error.Fatalf(
			"Server Shutdown: %v",
			err,
		)
	}

	log.Logging.Access.Infof(
		"Application Stopped",
	)

}

func nrLogsEndpoint(region string) string {
	switch region {
	case "EU", "eu", "Eu":
		return "https://log-api.eu.newrelic.com/log/v1"
	default:
		return "https://log-api.newrelic.com/log/v1"
	}
}
