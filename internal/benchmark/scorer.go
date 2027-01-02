package benchmark

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/Izzetee/pipimink/internal/config"
)

// Scorer evaluates model responses. Deterministic and format-check tasks are scored locally;
// LLM-judge tasks are sent to a configurable judge model.
type Scorer struct {
	judgeProvider config.ProviderConfig // resolved provider config (with per-model overrides applied)
	judgeModel    string
	maxTokens     int // max_tokens for Anthropic judge requests
	httpClient    *http.Client
}

// NewScorer creates a scorer backed by the given judge model endpoint.
// The provider config should already have per-model overrides applied via ForModel().
// maxTokens sets the Anthropic max_tokens budget; values <= 0 fall back to 12800.
func NewScorer(judgeProvider config.ProviderConfig, judgeModel string, maxTokens int) *Scorer {
	if maxTokens <= 0 {
		maxTokens = 12800
	}
	return &Scorer{
		judgeProvider: judgeProvider,
		judgeModel:    judgeModel,
		maxTokens:     maxTokens,
		httpClient:    &http.Client{Timeout: judgeProvider.Timeout},
	}
}

// Score evaluates a model's response to a task and returns a normalised score in [0.0, 1.0].
func (s *Scorer) Score(ctx context.Context, task Task, response string) float64 {
	switch task.ScoringMethod {
	case ScoringDeterministic:
		return s.scoreDeterministic(task.ExpectedAnswer, response)
	case ScoringFormat:
		if task.FormatValidator != nil {
			return task.FormatValidator(response)
		}
		return 0.0
	case ScoringLLMJudge:
		return s.scoreLLMJudge(ctx, task, response)
	default:
		log.Printf("benchmark: unknown scoring method %q for task %s", task.ScoringMethod, task.ID)
		return 0.0
	}
}

// scoreDeterministic returns 1.0 when the response contains the expected answer
// (case-insensitive substring match), 0.0 otherwise.
func (s *Scorer) scoreDeterministic(expected, response string) float64 {
	return containsExpected(expected, response)
}

func containsExpected(expected, response string) float64 {
	if strings.Contains(strings.ToLower(response), strings.ToLower(expected)) {
		return 1.0
	}
	return 0.0
}

// scoreLLMJudge asks the judge model to rate each criterion independently on a 0–10
// scale. The final score is the average of all criterion scores, normalised to [0.0, 1.0].
// Returns 0.0 on any error.
func (s *Scorer) scoreLLMJudge(ctx context.Context, task Task, response string) float64 {
	if s.judgeProvider.BaseURL == "" || s.judgeModel == "" {
		log.Printf("benchmark: judge not configured, skipping LLM judge for task %s", task.ID)
		return 0.0
	}

	// Build numbered criteria list for the prompt.
	criteriaLines := make([]string, len(task.JudgeCriteria))
	for i, c := range task.JudgeCriteria {
		criteriaLines[i] = fmt.Sprintf("%d. %s: %s", i+1, c.Name, c.Description)
	}
	criteriaText := strings.Join(criteriaLines, "\n")

	// Build the expected JSON keys so the judge knows what to return.
	exampleKeys := make([]string, len(task.JudgeCriteria))
	for i, c := range task.JudgeCriteria {
		exampleKeys[i] = fmt.Sprintf("%q: <0-10>", c.Name)
	}

	systemMsg := fmt.Sprintf(
		"You are an objective AI response evaluator. Score each criterion independently on a scale of 0 to 10.\n"+
			"Use the full range: 0=completely missing or wrong, 3=poor, 5=mediocre, 7=good, 9=excellent, 10=perfect.\n"+
			"%s\n"+
			"Return ONLY a JSON object in this exact format (no other text):\n"+
			"{\"scores\": {%s}, \"reason\": \"<one sentence overall summary>\"}",
		strictnessGuidance(task.JudgeStrictness),
		strings.Join(exampleKeys, ", "),
	)

	userMsg := fmt.Sprintf(
		"Task prompt:\n%s\n\nModel response:\n%s\n\nCriteria to score (0–10 each):\n%s",
		task.Prompt, response, criteriaText,
	)

	var body []byte
	var url string
	var err error

	switch {
	case s.judgeProvider.Type == config.ProviderTypeAnthropic:
		body, url, err = s.buildAnthropicRequest(systemMsg, userMsg)
	case s.judgeProvider.UsesResponsesAPI():
		body, url, err = s.buildResponsesRequest(systemMsg, userMsg)
	default:
		body, url, err = s.buildOpenAIRequest(systemMsg, userMsg)
	}
	if err != nil {
		log.Printf("benchmark: judge marshal error for task %s: %v", task.ID, err)
		return 0.0
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		log.Printf("benchmark: judge request creation error for task %s: %v", task.ID, err)
		return 0.0
	}
	req.Header.Set("Content-Type", "application/json")

	switch s.judgeProvider.Type {
	case config.ProviderTypeAnthropic:
		if s.judgeProvider.APIKey != "" {
			req.Header.Set("x-api-key", s.judgeProvider.APIKey)
		}
		req.Header.Set("anthropic-version", "2023-06-01")
	default:
		if s.judgeProvider.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+s.judgeProvider.APIKey)
		}
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		log.Printf("benchmark: judge HTTP error for task %s: %v", task.ID, err)
		return 0.0
	}
	defer func() { _ = resp.Body.Close() }()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		log.Printf("benchmark: judge response read error for task %s: %v", task.ID, err)
		return 0.0
	}

	log.Printf("benchmark: judge response status=%d bytes=%d", resp.StatusCode, buf.Len())

	// Extract text content from the response based on provider type.
	content, err := s.extractJudgeContent(buf.Bytes())
	if err != nil {
		log.Printf("benchmark: judge response parse error for task %s: %v", task.ID, err)
		return 0.0
	}

	// Extract the JSON object from the content (the judge may add surrounding text).
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start == -1 || end <= start {
		log.Printf("benchmark: judge returned no JSON for task %s", task.ID)
		return 0.0
	}

	var judgeResult struct {
		Scores map[string]float64 `json:"scores"`
		Reason string             `json:"reason"`
	}
	if err := json.Unmarshal([]byte(content[start:end+1]), &judgeResult); err != nil {
		log.Printf("benchmark: judge JSON parse error for task %s: %v", task.ID, err)
		return 0.0
	}

	if len(judgeResult.Scores) == 0 {
		log.Printf("benchmark: judge returned no criterion scores for task %s", task.ID)
		return 0.0
	}

	// Average all criterion scores and normalise from [0,10] to [0.0,1.0].
	sum := 0.0
	for name, score := range judgeResult.Scores {
		if score < 0 || score > 10 {
			log.Printf("benchmark: judge out-of-range score %.1f for criterion %q task %s", score, name, task.ID)
			score = max(0, min(10, score))
		}
		sum += score
	}
	normalised := (sum / float64(len(judgeResult.Scores))) / 10.0
	log.Printf("benchmark: judge scores %v (avg=%.2f) for task %s", judgeResult.Scores, normalised, task.ID)
	return normalised
}

// strictnessGuidance returns a grading-severity instruction for the judge system prompt,
// keyed by a task's JudgeStrictness level (1=lenient … 5=strict). The level is normalised
// to [1,5] first, with the zero value mapped to the neutral default.
func strictnessGuidance(level int) string {
	switch NormalizeStrictness(level) {
	case 1:
		return "Grading severity: VERY LENIENT. Reward effort and partial correctness generously. " +
			"Award high scores as long as the response is roughly on the right track or approximately correct. " +
			"Do not penalise minor errors, omissions, style, or missing detail."
	case 2:
		return "Grading severity: LENIENT. Give the response the benefit of the doubt. " +
			"Award high scores when the core of the answer is correct, treating small mistakes and omissions gently."
	case 3:
		return "Grading severity: BALANCED. Grade fairly and objectively, using the full range of scores. " +
			"Reward what is correct and deduct proportionally for genuine errors or omissions."
	case 4:
		return "Grading severity: STRICT. Hold the response closely to each criterion. " +
			"Penalise inaccuracies, omissions, and deviations from the ideal answer; only well-executed responses should score highly."
	default: // 5
		return "Grading severity: VERY STRICT. Demand near-perfect adherence to every criterion. " +
			"Award high scores only when the response is essentially flawless and complete; any inaccuracy, omission, or deviation must substantially lower the score."
	}
}

// buildOpenAIRequest builds the JSON payload and URL for an OpenAI-compatible judge request.
func (s *Scorer) buildOpenAIRequest(systemMsg, userMsg string) ([]byte, string, error) {
	payload := map[string]interface{}{
		"model":       s.judgeModel,
		"temperature": 0.0,
		"messages": []map[string]string{
			{"role": "system", "content": systemMsg},
			{"role": "user", "content": userMsg},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, "", err
	}
	return body, s.judgeProvider.ChatCompletionsURL(), nil
}

// buildResponsesRequest builds the JSON payload and URL for an OpenAI Responses API judge
// request. The prompt is sent in "input"; temperature and max_output_tokens are omitted so
// reasoning models are not rejected.
func (s *Scorer) buildResponsesRequest(systemMsg, userMsg string) ([]byte, string, error) {
	payload := map[string]interface{}{
		"model": s.judgeModel,
		"input": []map[string]interface{}{
			{"role": "system", "content": systemMsg},
			{"role": "user", "content": userMsg},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, "", err
	}
	return body, s.judgeProvider.ResponsesURL(), nil
}

// buildAnthropicRequest builds the JSON payload and URL for an Anthropic Messages API judge request.
func (s *Scorer) buildAnthropicRequest(systemMsg, userMsg string) ([]byte, string, error) {
	payload := map[string]interface{}{
		"model":      s.judgeModel,
		"max_tokens": s.maxTokens,
		"system":     systemMsg,
		"messages": []map[string]string{
			{"role": "user", "content": userMsg},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, "", err
	}
	return body, s.judgeProvider.BaseURL + "/v1/messages", nil
}

// extractJudgeContent extracts the text content from a judge API response,
// handling OpenAI Chat Completions, OpenAI Responses, and Anthropic response formats.
func (s *Scorer) extractJudgeContent(body []byte) (string, error) {
	switch {
	case s.judgeProvider.Type == config.ProviderTypeAnthropic:
		return extractAnthropicContent(body)
	case s.judgeProvider.UsesResponsesAPI():
		return extractResponsesContent(body)
	default:
		return extractOpenAIContent(body)
	}
}

// extractOpenAIContent extracts text from an OpenAI-compatible chat completions response.
func extractOpenAIContent(body []byte) (string, error) {
	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", fmt.Errorf("error decoding OpenAI response: %w", err)
	}
	if len(apiResp.Choices) == 0 {
		return "", fmt.Errorf("missing or empty choices in OpenAI response")
	}
	return apiResp.Choices[0].Message.Content, nil
}

// extractResponsesContent extracts text from an OpenAI Responses API response.
// It concatenates every "output_text" part in "message" items, honours a top-level
// "output_text" convenience field, and surfaces API errors.
func extractResponsesContent(body []byte) (string, error) {
	var apiResp struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		OutputText string `json:"output_text"`
		Output     []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", fmt.Errorf("error decoding Responses API response: %w", err)
	}
	if apiResp.Error != nil && apiResp.Error.Message != "" {
		return "", fmt.Errorf("responses API error: %s", apiResp.Error.Message)
	}
	var sb strings.Builder
	for _, item := range apiResp.Output {
		if item.Type != "message" {
			continue
		}
		for _, part := range item.Content {
			if part.Type == "output_text" {
				sb.WriteString(part.Text)
			}
		}
	}
	text := sb.String()
	if text == "" {
		text = apiResp.OutputText
	}
	if text == "" {
		return "", fmt.Errorf("missing text in Responses API output")
	}
	return text, nil
}

// extractAnthropicContent extracts text from an Anthropic Messages API response.
func extractAnthropicContent(body []byte) (string, error) {
	var result struct {
		StopReason  string `json:"stop_reason"`
		StopDetails struct {
			Category    string `json:"category"`
			Explanation string `json:"explanation"`
		} `json:"stop_details"`
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("error decoding Anthropic response: %w", err)
	}
	// A refusal is a valid 200 response with empty content and stop_reason=refusal.
	// Surface it as a distinct error so it isn't mistaken for a parsing failure.
	if result.StopReason == "refusal" {
		reason := result.StopDetails.Explanation
		if reason == "" {
			if result.StopDetails.Category != "" {
				reason = "blocked by provider usage policy (category: " + result.StopDetails.Category + ")"
			} else {
				reason = "blocked by provider usage policy"
			}
		}
		return "", fmt.Errorf("model refused the request: %s", reason)
	}
	if len(result.Content) == 0 {
		return "", fmt.Errorf("missing or empty content in Anthropic response")
	}
	// Extended-thinking models emit one or more "thinking" blocks (which have no
	// text) before the "text" block, so return the first block that carries text.
	for _, block := range result.Content {
		if block.Text != "" {
			return block.Text, nil
		}
	}
	if result.StopReason == "max_tokens" {
		return "", fmt.Errorf("response truncated at max_tokens before any text was produced (extended thinking consumed the token budget) — increase ANTHROPIC_MAX_TOKENS")
	}
	return "", fmt.Errorf("missing text in Anthropic content block")
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
