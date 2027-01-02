package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Izzetee/pipimink/internal/config"
)

// settingResponse is the JSON shape for a single setting in the API response.
type settingResponse struct {
	Key         string                    `json:"key"`
	Value       interface{}               `json:"value"`
	Type        config.SettingType        `json:"type"`
	Label       string                    `json:"label"`
	Description string                    `json:"description"`
	Required    bool                      `json:"required"`
	DependsOn   string                    `json:"dependsOn,omitempty"`
	Validation  *config.SettingValidation `json:"validation,omitempty"`
}

// settingsMapResponse groups settings by category.
type settingsMapResponse struct {
	Routing       []settingResponse `json:"routing"`
	Cache         []settingResponse `json:"cache"`
	Database      []settingResponse `json:"database"`
	Server        []settingResponse `json:"server"`
	Benchmarking  []settingResponse `json:"benchmarking"`
	Observability []settingResponse `json:"observability"`
}

type providerOptionResponse struct {
	ID            string                `json:"id"`
	Name          string                `json:"name"`
	APIKeyEnvVars []string              `json:"apiKeyEnvVars"`
	Models        []modelOptionResponse `json:"models"`
}

type modelOptionResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type getSettingsResponse struct {
	Settings        settingsMapResponse      `json:"settings"`
	ProviderOptions []providerOptionResponse `json:"providerOptions"`
}

// handleGetSettings returns all settings grouped by category plus provider options.
// Auth: admin (enforced by middleware)
func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	s.settingsMutex.RLock()
	settings := s.buildSettingsMap()
	s.settingsMutex.RUnlock()

	resp := getSettingsResponse{
		Settings:        settings,
		ProviderOptions: s.buildProviderOptions(),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// patchSettingsRequest is the expected body for PATCH /admin/settings.
type patchSettingsRequest struct {
	Changes []settingChange `json:"changes"`
}

type settingChange struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

// handlePatchSettings applies setting changes to .env and in-memory config.
//
// @Summary      Update settings
// @Description  Writes the changes to .env and the in-memory configuration. Answers 409 when CONFIG_READONLY is set.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        X-API-Key  header  string  true  "Admin API key"
// @Param        request  body  patchSettingsRequest  true  "Settings changes"
// @Success      200  {object}  getSettingsResponse
// @Failure      400  {string}  string  "Unknown key, invalid body or invalid token lifetime settings"
// @Failure      401  {string}  string  "Unauthorized"
// @Failure      409  {string}  string  "Configuration is read-only (CONFIG_READONLY=true)"
// @Router       /admin/settings [patch]
// Auth: admin (enforced by middleware)
func (s *Server) handlePatchSettings(w http.ResponseWriter, r *http.Request) {
	var req patchSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.Changes) == 0 {
		http.Error(w, "No changes provided", http.StatusBadRequest)
		return
	}

	// Validate all keys exist in registry
	for _, ch := range req.Changes {
		if config.FindSettingDef(ch.Key) == nil {
			http.Error(w, "Unknown setting key: "+ch.Key, http.StatusBadRequest)
			return
		}
	}

	// A masked DATABASE_URL sent back from the console would replace the real password.
	for _, ch := range req.Changes {
		if ch.Key == "DATABASE_URL" && strings.Contains(config.ValueToEnvString(ch.Value), "****") {
			http.Error(w, "DATABASE_URL contains the masked password; send the full value", http.StatusBadRequest)
			return
		}
	}

	// Serialises patches, so that two of them cannot combine into a pair neither one validated.
	s.settingsMutex.Lock()
	defer s.settingsMutex.Unlock()

	if err := validateUserTokenTTLChanges(s.config, req.Changes); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Build env updates map
	envUpdates := make(map[string]string, len(req.Changes))
	for _, ch := range req.Changes {
		envUpdates[ch.Key] = config.ValueToEnvString(ch.Value)
	}

	// Persist to .env
	if err := config.PatchDotEnv(envUpdates); err != nil {
		log.Printf("Error patching .env: %v", err)
		http.Error(w, "Failed to persist settings", http.StatusInternalServerError)
		return
	}

	// Update in-memory config
	for _, ch := range req.Changes {
		if err := config.SetSettingValue(s.config, ch.Key, ch.Value); err != nil {
			log.Printf("Warning: failed to set in-memory config for %s: %v", ch.Key, err)
		}
	}

	// Return updated settings
	resp := getSettingsResponse{
		Settings:        s.buildSettingsMap(),
		ProviderOptions: s.buildProviderOptions(),
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// validateUserTokenTTLChanges checks the token lifetime settings of a patch before anything is
// written: each value is a non-negative duration string, each key appears once, and the pair
// the patch would produce passes config.ValidateUserTokenTTL.
func validateUserTokenTTLChanges(cfg *config.Config, changes []settingChange) error {
	def, max := cfg.UserTokenDefaultTTL, cfg.UserTokenMaxTTL
	seen := map[string]bool{}
	for _, ch := range changes {
		var target *time.Duration
		switch ch.Key {
		case "USER_TOKEN_DEFAULT_TTL":
			target = &def
		case "USER_TOKEN_MAX_TTL":
			target = &max
		default:
			continue
		}
		if seen[ch.Key] {
			return fmt.Errorf("%s is set more than once", ch.Key)
		}
		seen[ch.Key] = true
		str, ok := ch.Value.(string)
		if !ok {
			return fmt.Errorf("%s must be a duration string", ch.Key)
		}
		d, err := time.ParseDuration(str)
		if err != nil || d < 0 {
			return fmt.Errorf("%s must be a non-negative duration", ch.Key)
		}
		*target = d
	}
	if len(seen) == 0 {
		return nil
	}
	return config.ValidateUserTokenTTL(def, max)
}

// buildSettingsMap constructs the settings response from the registry and current config.
// The caller holds settingsMutex.
func (s *Server) buildSettingsMap() settingsMapResponse {
	byCategory := config.RegistryByCategory()
	toResponses := func(cat config.SettingCategory) []settingResponse {
		defs := byCategory[cat]
		out := make([]settingResponse, 0, len(defs))
		for _, def := range defs {
			value := config.GetSettingValue(s.config, def.Key)
			// Mask secret values
			if def.Type == config.SettingTypeSecret {
				if str, ok := value.(string); ok && len(str) > 0 {
					value = maskValue(str)
				}
			}
			if def.Key == "DATABASE_URL" {
				if str, ok := value.(string); ok {
					value = maskDatabaseURL(str)
				}
			}
			out = append(out, settingResponse{
				Key:         def.Key,
				Value:       value,
				Type:        def.Type,
				Label:       def.Label,
				Description: def.Description,
				Required:    def.Required,
				DependsOn:   def.DependsOn,
				Validation:  def.Validation,
			})
		}
		return out
	}
	return settingsMapResponse{
		Routing:       toResponses(config.CategoryRouting),
		Cache:         toResponses(config.CategoryCache),
		Database:      toResponses(config.CategoryDatabase),
		Server:        toResponses(config.CategoryServer),
		Benchmarking:  toResponses(config.CategoryBenchmarking),
		Observability: toResponses(config.CategoryObservability),
	}
}

// buildProviderOptions constructs the provider dropdown data from config and model collection.
func (s *Server) buildProviderOptions() []providerOptionResponse {
	s.providerMutex.RLock()
	providers := s.config.Providers
	s.providerMutex.RUnlock()

	s.modelMutex.RLock()
	enabledModels := s.modelCollection.GetEnabledModels()
	s.modelMutex.RUnlock()

	out := make([]providerOptionResponse, 0, len(providers))
	for _, p := range providers {
		if !p.Enabled {
			continue
		}

		// Collect API key env vars
		envVars := []string{}
		if p.APIKeyEnv != "" {
			envVars = append(envVars, p.APIKeyEnv)
		}
		for _, mc := range p.ModelConfigs {
			if mc.APIKeyEnv != "" {
				// Deduplicate
				found := false
				for _, ev := range envVars {
					if ev == mc.APIKeyEnv {
						found = true
						break
					}
				}
				if !found {
					envVars = append(envVars, mc.APIKeyEnv)
				}
			}
		}

		// Collect models: prefer enabled models from DB, fall back to static list
		modelOpts := []modelOptionResponse{}
		for name, info := range enabledModels {
			if info.Source == p.Name {
				modelOpts = append(modelOpts, modelOptionResponse{ID: name, Name: name})
			}
		}
		if len(modelOpts) == 0 {
			for _, name := range p.ModelNames() {
				modelOpts = append(modelOpts, modelOptionResponse{ID: name, Name: name})
			}
		}

		out = append(out, providerOptionResponse{
			ID:            p.Name,
			Name:          p.Name,
			APIKeyEnvVars: envVars,
			Models:        modelOpts,
		})
	}
	return out
}

// maskValue returns a masked version of a secret string: a fixed mask for values shorter
// than 16 characters, the mask plus the last 4 characters otherwise.
func maskValue(s string) string {
	const mask = "••••••••••••••"
	if len(s) < 16 {
		return mask
	}
	return mask + s[len(s)-4:]
}

var queryPasswordPattern = regexp.MustCompile(`(^|&)password=[^&]*`)

// maskDatabaseURL replaces the password of a connection URL with "****" and keeps scheme,
// user, host and path visible. A value that is not a URL (for example a key/value DSN) is
// masked completely.
func maskDatabaseURL(raw string) string {
	if raw == "" {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "****"
	}
	u.RawQuery = queryPasswordPattern.ReplaceAllString(u.RawQuery, "${1}password=****")
	if pw, ok := u.User.Password(); ok && pw != "" {
		user := url.User(u.User.Username())
		u.User = user
		return strings.Replace(u.String(), "://"+user.String()+"@", "://"+user.String()+":****@", 1)
	}
	return u.String()
}
