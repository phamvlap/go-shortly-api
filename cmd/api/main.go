package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/phamvlap/shortly-api/internal/bootstrap"
	"github.com/phamvlap/shortly-api/internal/config"

	_ "ariga.io/atlas-provider-gorm/gormschema" // Import the GORM Atlas provider
)

const apiShutdownTimeout = 15 * time.Second

//	@title			Shortly API
//	@version		1.0
//	@description	This is a simple API for the Shortly application.
//	@termsOfService	http://swagger.io/terms/

//	@BasePath	/

// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Paste your JWT token (the "Bearer " prefix is added automatically if omitted).
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	app, cleanup, err := bootstrap.NewAPI(cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	listenErrCh := make(chan error, 1)
	go func() {
		listenErrCh <- app.Listen(":" + cfg.App.Port)
	}()

	select {
	case err := <-listenErrCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), apiShutdownTimeout)
		defer cancel()
		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			return err
		}
		return <-listenErrCh
	}
}
