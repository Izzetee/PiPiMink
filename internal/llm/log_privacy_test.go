package llm

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/internal/config"
	"github.com/Izzetee/pipimink/internal/models"

	"github.com/stretchr/testify/assert"
)

// captureLog redirects the standard logger into a buffer until the test ends.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &buf
}

func TestRoutingLogsCarryNoPromptOrReason(t *testing.T) {
	const prompt = "SECRET-PROMPT-TEXT"
	const reason = "SECRET-REASON-TEXT"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"modelname\": \"gpt-4\", \"reason\": \"` + reason + `\"}"}}]}`))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		Providers:              []config.ProviderConfig{{Name: "openai", Type: config.ProviderTypeOpenAICompatible, BaseURL: srv.URL, APIKey: "k", Timeout: 5 * time.Second}},
		ModelSelectionModel:    "gpt-4-turbo",
		ModelSelectionProvider: "openai",
		DefaultChatModel:       "gpt-4-turbo",
	})
	buf := captureLog(t)

	result, err := client.DecideModelBasedOnCapabilities(prompt, map[string]models.ModelInfo{
		"gpt-4": {Source: "openai", Tags: `{"strengths":["code"],"weaknesses":[]}`, Enabled: true},
	})
	assert.NoError(t, err)
	assert.Equal(t, "gpt-4", result.ModelName)
	assert.NotEmpty(t, buf.String())
	assert.NotContains(t, buf.String(), prompt)
	assert.NotContains(t, buf.String(), reason)
}

func TestTagLogsCarryNoTagOutput(t *testing.T) {
	const marker = "SECRET-TAG-TEXT"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"strengths\": [\"` + marker + `\"], \"weaknesses\": [\"x\"]}"}}]}`))
	}))
	defer srv.Close()

	provider := config.ProviderConfig{Name: "openai", Type: config.ProviderTypeOpenAICompatible, BaseURL: srv.URL, APIKey: "k", Timeout: 5 * time.Second}
	client := NewClient(&config.Config{Providers: []config.ProviderConfig{provider}})
	buf := captureLog(t)

	tags, _, _, err := client.GetModelTags("gpt-4", provider)
	assert.NoError(t, err)
	assert.Contains(t, tags, marker)
	assert.NotContains(t, buf.String(), marker)
}
