package main

import (
	"log"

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

	app, cleanup, err := bootstrap.NewAPI(cfg)
	if err != nil {
		return err
	}

	defer cleanup()

	err = app.Listen(":" + cfg.App.Port)
	if err != nil {
		return err
	}

	log.Printf("Server is running on port %s", cfg.App.Port)

	return nil
}
