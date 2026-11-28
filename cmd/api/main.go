package main

import (
	"log"

	"github.com/phamvlap/shortly-api/internal/bootstrap"
	"github.com/phamvlap/shortly-api/internal/config"

	_ "ariga.io/atlas-provider-gorm/gormschema" // Import the GORM Atlas provider
)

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

	err = app.Listen(":" + cfg.App.Port)
	if err != nil {
		return err
	}

	log.Printf("Server is running on port %s", cfg.App.Port)

	return nil
}
