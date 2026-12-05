package translatable

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/nicolasbonnici/gorest/databasetest"
	gorestplugin "github.com/nicolasbonnici/gorest/plugin"
	"github.com/nicolasbonnici/gorest/pluginloader"
)

func TestNewPlugin(t *testing.T) {
	plugin := NewPlugin()

	if plugin == nil {
		t.Fatal("NewPlugin() returned nil")
	}

	if plugin.Name() != "translatable" {
		t.Errorf("Name() = %v, want 'translatable'", plugin.Name())
	}
}

func TestTranslatablePlugin_Initialize(t *testing.T) {
	plugin := &TranslatablePlugin{}

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{
			name:    "empty config uses defaults",
			config:  map[string]interface{}{},
			wantErr: false,
		},
		{
			name: "valid config",
			config: map[string]interface{}{
				"allowed_types":        []interface{}{"posts", "articles"},
				"supported_locales":    []interface{}{"en", "fr"},
				"default_locale":       "en",
				"pagination_limit":     20,
				"max_pagination_limit": 100,
				"max_content_length":   10240,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := plugin.Initialize(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("Initialize() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTranslatablePlugin_MigrationDependencies(t *testing.T) {
	plugin := &TranslatablePlugin{}
	deps := plugin.MigrationDependencies()

	// Auth plugin is now merged into core, so no external migration dependencies needed
	if len(deps) != 0 {
		t.Errorf("MigrationDependencies() should return empty slice, got %v", deps)
	}
}

// The loader refuses unguarded write routes from v0.8.0; mounting through it
// in strict mode proves every mutation carries an RBAC guard.
func TestWriteRoutesAreGuarded(t *testing.T) {
	prev := pluginloader.StrictWriteGuards
	pluginloader.StrictWriteGuards = true
	t.Cleanup(func() { pluginloader.StrictWriteGuards = prev })

	p := NewPlugin().(*TranslatablePlugin)
	if err := p.Initialize(map[string]any{"database": &databasetest.Fake{}}); err != nil {
		t.Fatal(err)
	}
	registry := gorestplugin.NewPluginRegistry()
	registry.Register(p)
	app := fiber.New()

	if err := pluginloader.SetupPluginEndpoints(registry, app, app); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/translations", "/translations/post/" + uuid.NewString() + "/translate"} {
		resp, err := app.Test(httptest.NewRequest(fiber.MethodPost, path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != fiber.StatusUnauthorized {
			t.Errorf("anonymous POST %s = %d, want 401", path, resp.StatusCode)
		}
	}
}

func TestInitializeRejectsWrongTypes(t *testing.T) {
	p := NewPlugin().(*TranslatablePlugin)
	if err := p.Initialize(map[string]any{"default_locale": 3}); err == nil {
		t.Fatal("a non-string default_locale must be rejected")
	}
}
