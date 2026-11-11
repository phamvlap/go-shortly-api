package main

import (
	"log"

	"github.com/phamvlap/shortly-api/internal/bootstrap"
	"github.com/phamvlap/shortly-api/internal/config"

	_ "ariga.io/atlas-provider-gorm/gormschema"      // Import the GORM Atlas provider
	_ "github.com/phamvlap/shortly-api/cmd/api/docs" // Import the generated Swagger docs
)

// @title Shortly API
// @version 1.0
// @description This is a simple API for the Shortly application.
// @termsOfService http://swagger.io/terms/

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and then your JWT token. Example: "Bearer <token>"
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
