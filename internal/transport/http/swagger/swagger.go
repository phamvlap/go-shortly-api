package swagger

import (
	"html/template"

	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/phamvlap/shortly-api/cmd/api/docs"
	"github.com/phamvlap/shortly-api/internal/config"
)

// Register configures Swagger metadata and mounts the Swagger UI route when enabled.
func Register(app *fiber.App, appCfg config.AppConfig, swagCfg config.SwaggerConfig) {
	if !swagCfg.Enabled {
		return
	}

	docs.SwaggerInfo.Title = appCfg.Name + " API"
	docs.SwaggerInfo.Host = swagCfg.Host
	if swagCfg.BasePath != "" {
		docs.SwaggerInfo.BasePath = swagCfg.BasePath
	}

	app.Get(swagCfg.Path, swaggo.New(swaggo.Config{
		Title:                  docs.SwaggerInfo.Title,
		DeepLinking:            true,
		DocExpansion:           "list",
		DisplayRequestDuration: true,
		PersistAuthorization:   swagCfg.PersistAuth,
		Filter: swaggo.FilterConfig{
			Enabled: swagCfg.FilterEnabled,
		},
		RequestInterceptor: template.JS(`function(req) {
			var auth = req.headers && (req.headers.Authorization || req.headers.authorization);
			if (auth && !/^Bearer\s+/i.test(auth)) {
				req.headers.Authorization = "Bearer " + auth;
				if (req.headers.authorization) {
					delete req.headers.authorization;
				}
			}
			return req;
		}`),
	}))
}
