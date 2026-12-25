package main

import (
	"fmt"
	"io"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"
	"github.com/phamvlap/shortly-api/internal/infrastructure/persistence/postgres/model"
)

func main() {
	statements, err := gormschema.New("postgres").Load(
		&model.UserModel{},
		&model.VerificationCodeModel{},
		&model.RefreshTokenModel{},
		&model.URLModel{},
		&model.TagModel{},
		&model.URLTagModel{},
	)

	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load schema: %v\n", err)
		os.Exit(1)
	}

	io.WriteString(os.Stdout, statements)

	analyticsSQL, err := os.ReadFile("internal/infrastructure/persistence/postgres/schema/analytics.sql")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read analytics.sql: %v\n", err)
		os.Exit(1)
	}

	io.WriteString(os.Stdout, string(analyticsSQL))
}
