package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// ErrConfigReadOnly is returned by the write helper when CONFIG_READONLY is set.
var ErrConfigReadOnly = errors.New("configuration is read-only (CONFIG_READONLY=true)")

// ReadOnly reports whether the service must not write configuration files. It reads the
// environment on every call. An unparsable non-empty value counts as true (fail closed).
func ReadOnly() bool {
	v := os.Getenv("CONFIG_READONLY")
	if v == "" {
		return false
	}
	b, err := strconv.ParseBool(v)
	return err != nil || b
}

// ProvidersPath returns the providers file: PROVIDERS_FILE when set, else providers.json
// in the working directory.
func ProvidersPath() string {
	if p := os.Getenv("PROVIDERS_FILE"); p != "" {
		return p
	}
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "providers.json")
}

var keyNamePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// reservedNames are read by PiPiMink itself or injected by a platform; the settings registry
// keys are reserved as well (checked in ValidateKeyName).
var reservedNames = map[string]bool{
	"ENVIRONMENT": true, "LOG_LEVEL": true, "ENABLE_CORS": true, "RATE_LIMIT_ENABLED": true,
	"TAGGING_MAX_TOKENS": true, "ANTHROPIC_MAX_TOKENS": true, "OPENAI_BASE_URL": true,
	"TRUSTED_PROXIES": true, "MAX_REQUEST_SIZE": true,
	"CONFIG_READONLY": true, "PROVIDERS_FILE": true,
	"HOME": true, "HOSTNAME": true, "PATH": true,
	// read by the Go runtime and the HTTP/TLS stack
	"HTTP_PROXY": true, "HTTPS_PROXY": true, "NO_PROXY": true, "SSL_CERT_FILE": true, "SSL_CERT_DIR": true,
	"GODEBUG": true, "GOMAXPROCS": true, "GOMEMLIMIT": true,
}

var reservedPrefixes = []string{"OAUTH_", "SESSION_", "PG", "KUBERNETES_", "OTEL_"}

// ValidateKeyName checks a variable name managed through the API (vault name or api_key_env).
// Reserved names stay manageable through PATCH /admin/settings.
func ValidateKeyName(name string) error {
	if !keyNamePattern.MatchString(name) {
		return fmt.Errorf("invalid variable name: must match %s", keyNamePattern.String())
	}
	if reservedNames[name] || FindSettingDef(name) != nil {
		return fmt.Errorf("variable name %s is reserved for PiPiMink configuration", name)
	}
	for _, p := range reservedPrefixes {
		if strings.HasPrefix(name, p) {
			return fmt.Errorf("variable name %s is reserved (prefix %s)", name, p)
		}
	}
	return nil
}

// ValidateProviderKeyNames validates every non-empty api_key_env of a provider and its
// model configs; empty names (keyless local providers) are allowed.
func ValidateProviderKeyNames(providerKeyEnv string, mcs []ModelConfig) error {
	if providerKeyEnv != "" {
		if err := ValidateKeyName(providerKeyEnv); err != nil {
			return err
		}
	}
	return ValidateModelConfigKeyNames(mcs)
}

// ValidateModelConfigKeyNames validates every non-empty model config api_key_env.
func ValidateModelConfigKeyNames(mcs []ModelConfig) error {
	for _, mc := range mcs {
		if mc.APIKeyEnv != "" {
			if err := ValidateKeyName(mc.APIKeyEnv); err != nil {
				return err
			}
		}
	}
	return nil
}
