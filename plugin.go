package translatable

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/nicolasbonnici/gorest-translatable/migrations"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/plugin"
)

const modulePath = "github.com/nicolasbonnici/gorest-translatable"

var (
	_ plugin.Plugin            = (*TranslatablePlugin)(nil)
	_ plugin.EndpointSetup     = (*TranslatablePlugin)(nil)
	_ plugin.ManifestProvider  = (*TranslatablePlugin)(nil)
	_ plugin.MigrationProvider = (*TranslatablePlugin)(nil)
	_ plugin.OpenAPIProvider   = (*TranslatablePlugin)(nil)
)

type TranslatablePlugin struct {
	config     Config
	db         database.Database
	service    *TranslatableService
	translator Translator
}

func NewPlugin() plugin.Plugin {
	return &TranslatablePlugin{}
}

func (p *TranslatablePlugin) Name() string {
	return "translatable"
}

func (p *TranslatablePlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Version: plugin.ModuleVersion(modulePath),
		GoREST:  ">=0.8.0 <0.9.0",
		WriteRoutes: []plugin.Route{
			{Method: fiber.MethodPost, Path: "/translations"},
			{Method: fiber.MethodPut, Path: "/translations/:id"},
			{Method: fiber.MethodDelete, Path: "/translations/:id"},
			{Method: fiber.MethodPost, Path: "/translations/:type/:id/translate"},
		},
	}
}

func (p *TranslatablePlugin) Initialize(raw map[string]any) error {
	cfg, env, err := plugin.DecodeConfig[Config](raw)
	if err != nil {
		return err
	}
	cfg.Database = env.DB
	cfg.AuthMiddleware = env.AuthMiddleware()
	p.config, p.db = *cfg, env.DB
	p.service = NewTranslatableService(p.db, &p.config)
	return nil
}

func (p *TranslatablePlugin) GetService() *TranslatableService {
	return p.service
}

// The four methods below make the plugin itself the translation store a
// dependent plugin (gorest-ai) receives through plugin.Env.Deps, so it reads
// and writes translations through this plugin rather than its table.

func (p *TranslatablePlugin) DefaultLocale() string   { return p.service.DefaultLocale() }
func (p *TranslatablePlugin) TargetLocales() []string { return p.service.TargetLocales() }

func (p *TranslatablePlugin) SourceContent(ctx context.Context, resourceType string, resourceID uuid.UUID, locale string) (string, error) {
	return p.service.SourceContent(ctx, resourceType, resourceID, locale)
}

func (p *TranslatablePlugin) UpsertContent(ctx context.Context, resourceType string, resourceID uuid.UUID, locale, content string, userID *uuid.UUID) error {
	return p.service.UpsertContent(ctx, resourceType, resourceID, locale, content, userID)
}

func (p *TranslatablePlugin) SetTranslator(t Translator) {
	p.translator = t
}

func (p *TranslatablePlugin) SetupEndpoints(router fiber.Router) error {
	if p.db == nil {
		return nil
	}

	RegisterRoutes(router, p.db, &p.config, &p.translator)
	return nil
}

func (p *TranslatablePlugin) MigrationSource() any {
	return migrations.GetMigrations()
}

func (p *TranslatablePlugin) MigrationDependencies() []string {
	return []string{}
}

func (p *TranslatablePlugin) GetOpenAPIResources() []plugin.OpenAPIResource {
	return []plugin.OpenAPIResource{{
		Name:          "translation",
		PluralName:    "translations",
		BasePath:      "/translations",
		Tags:          []string{"Translations"},
		ResponseModel: TranslatableResponseDTO{},
		CreateModel:   TranslatableCreateDTO{},
		UpdateModel:   TranslatableUpdateDTO{},
		Description:   "Multi-language content translations",
	}}
}
