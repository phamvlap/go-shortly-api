package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/phamvlap/shortly-api/internal/bootstrap"
	"github.com/phamvlap/shortly-api/internal/config"
)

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

	w, err := bootstrap.NewWorker(cfg)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return w.Run(ctx)
}
