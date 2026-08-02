package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/config"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/integration"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type IntegrationDeps struct {
	DB  *storage.Postgres
	R2  *storage.R2Storage
	Cfg *config.Config
}

func SetupIntegrationRoutes(app *fiber.App, deps IntegrationDeps) {
	repo := integration.NewRepository(deps.DB)
	svc := integration.NewService(repo)

	apiKeyHandler := integration.NewAPIKeyHandler(svc)
	lisHandler := integration.NewLISHandler(svc)
	pacsHandler := integration.NewPACSHandler(svc, deps.R2)

	api := app.Group("/api")

	// API Key Management (JWT-protected, admin)
	keyGroup := api.Group("/integration/api-keys", middleware.Protected(deps.Cfg.JWTSecret))
	keyGroup.Post("/", apiKeyHandler.Create)
	keyGroup.Get("/", apiKeyHandler.List)
	keyGroup.Delete("/:id", apiKeyHandler.Delete)

	// LIS Webhook (API Key auth)
	lisGroup := api.Group("/integration/lis", integration.APIKeyAuth(repo, "lis:write"))
	lisGroup.Post("/results", lisHandler.IngestResults)

	// LIS Read (JWT-protected for admin viewing)
	lisAdminGroup := api.Group("/integration/lis", middleware.Protected(deps.Cfg.JWTSecret))
	lisAdminGroup.Get("/results", lisHandler.List)
	lisAdminGroup.Get("/results/:id", lisHandler.GetByID)
	lisAdminGroup.Post("/results/:id/sync", lisHandler.SyncToOPD)

	// PACS Webhook (API Key auth)
	pacsGroup := api.Group("/integration/pacs", integration.APIKeyAuth(repo, "pacs:write"))
	pacsGroup.Post("/studies", pacsHandler.IngestStudy)

	// PACS Read (JWT-protected for admin viewing)
	pacsAdminGroup := api.Group("/integration/pacs", middleware.Protected(deps.Cfg.JWTSecret))
	pacsAdminGroup.Get("/studies", pacsHandler.List)
	pacsAdminGroup.Get("/studies/:id", pacsHandler.GetByID)
	pacsAdminGroup.Post("/studies/:id/sync", pacsHandler.SyncToOPD)
}
