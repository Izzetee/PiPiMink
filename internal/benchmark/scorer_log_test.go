package benchmark

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/internal/config"
)

func TestJudgeSuccessLogCarriesNoReason(t *testing.T) {
	const reason = "SECRET-JUDGE-REASON"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"scores\": {\"clarity\": 8}, \"reason\": \"` + reason + `\"}"}}]}`))
	}))
	defer srv.Close()

	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	scorer := NewScorer(config.ProviderConfig{Name: "j", Type: config.ProviderTypeOpenAICompatible, BaseURL: srv.URL, Timeout: 5 * time.Second}, "judge", 0)
	got := scorer.Score(context.Background(), Task{
		ID:            "t1",
		ScoringMethod: ScoringLLMJudge,
		Prompt:        "p",
		JudgeCriteria: []JudgeCriterion{{Name: "clarity", Description: "d"}},
	}, "response")

	if got != 0.8 {
		t.Fatalf("score = %v, want 0.8", got)
	}
	if !bytes.Contains(buf.Bytes(), []byte("judge scores")) {
		t.Errorf("expected the score log line, got %q", buf.String())
	}
	if bytes.Contains(buf.Bytes(), []byte(reason)) {
		t.Errorf("log contains the judge reason")
	}
}
