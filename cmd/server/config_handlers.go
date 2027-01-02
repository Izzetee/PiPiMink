package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/Izzetee/pipimink/internal/benchmark"

	"github.com/gorilla/mux"
)

// handleGetBenchmarkTasks returns all benchmark task configs from the DB.
func (s *Server) handleGetBenchmarkTasks(w http.ResponseWriter, r *http.Request) {
	cfgs, err := s.db.GetBenchmarkTaskConfigs()
	if err != nil {
		http.Error(w, `{"error":"failed to load benchmark tasks"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cfgs)
}

// maxTaskBody bounds the body of a task save.
const maxTaskBody = 1 << 20

// handleUpsertBenchmarkTask creates or updates a benchmark task config.
// Auth: admin (enforced by middleware)
//
// @Summary      Save a benchmark task
// @Description  Creates or updates a task. A missing or null field among expectation, good_example, bad_example, strip_markdown and checks keeps the stored value; an empty string, empty list or false clears it. A criterion without Weight keeps the weight of the stored criterion of that name; the first, second and further one with a blank name and description keep that of the first, second and further stored blank one. A null in judge_criteria is rejected. A criterion with a blank name and description is kept, but is no yardstick and is neither judged nor scored.
// @Description  A check has a kind (contains, not_contains, equals, max_words, min_words, max_lines, valid_json, matches), a value and an optional weight above 0 to 10. valid_json has no value: leave it out or send null or an empty string; it is returned as an empty string. Every other kind requires one: for max_words, min_words and max_lines a whole number from 0 to 100000, as number or string; for contains, not_contains, equals and matches a string, which may be empty only for equals. A matches pattern is RE2, at most 500 characters and 150 compiled instructions. This check counts exactly as written, even if it contradicts your expectation.
// @Description  Limits in characters: prompt 32000, expectation and expected answer 8000, each example 16000; at most 20 criteria (name 100, description 2000) and 10 checks. A stored value above its limit may be repeated unchanged.
// @Description  A new task_id has at most 200 printable characters (no control or format characters, no space other than U+0020) and is not "." or ".."; the id of a stored task stays usable.
// @Description  Error codes: invalid_task_id, task_too_large, duplicate_criterion, invalid_criterion, invalid_weight (criterion), invalid_check, invalid_text (NUL character), no_yardstick (nothing to score an enabled task by; a task that is switched off may lack a yardstick).
// @Tags         benchmark
// @Accept       json
// @Produce      json
// @Param        X-API-Key  header    string                         true  "Admin API key"
// @Param        task       body      benchmark.BenchmarkTaskConfig  true  "Task"
// @Success      200        {object}  map[string]string
// @Failure      400        {object}  map[string]string
// @Failure      401        {object}  map[string]string
// @Failure      413        {object}  map[string]string  "task_too_large: body above 1 MiB"
// @Failure      500        {object}  map[string]string
// @Router       /admin/benchmark-tasks [post]
func (s *Server) handleUpsertBenchmarkTask(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxTaskBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, `{"error":"task_too_large"}`, http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}
	var cfg benchmark.BenchmarkTaskConfig
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&cfg); err != nil {
		if errors.Is(err, benchmark.ErrInvalidCriterion) {
			http.Error(w, `{"error":"invalid_criterion"}`, http.StatusBadRequest)
			return
		}
		var wrongType *json.UnmarshalTypeError
		if errors.Is(err, benchmark.ErrInvalidCheck) || errors.As(err, &wrongType) && strings.HasPrefix(wrongType.Field, "checks") {
			http.Error(w, `{"error":"invalid_check"}`, http.StatusBadRequest)
			return
		}
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}
	if cfg.TaskID == "" {
		http.Error(w, `{"error":"task_id is required"}`, http.StatusBadRequest)
		return
	}

	if err := benchmark.ValidateText(cfg); err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	var invalid error
	err = s.db.SaveBenchmarkTaskConfig(r.Context(), cfg.TaskID, func(stored *benchmark.BenchmarkTaskConfig) (benchmark.BenchmarkTaskConfig, error) {
		var out benchmark.BenchmarkTaskConfig
		out, invalid = benchmark.PrepareSave(cfg, stored)
		return out, invalid
	})
	if invalid != nil {
		http.Error(w, `{"error":"`+invalid.Error()+`"}`, http.StatusBadRequest)
		return
	}
	if err != nil {
		log.Printf("benchmark: could not save task %.200q: %v", cfg.TaskID, err)
		http.Error(w, `{"error":"failed to save task"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// handleDeleteBenchmarkTask deletes a task config (builtin tasks are reset to defaults).
// Auth: admin (enforced by middleware)
func (s *Server) handleDeleteBenchmarkTask(w http.ResponseWriter, r *http.Request) {
	// The router matches the encoded path.
	taskID, err := url.PathUnescape(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, `{"error":"invalid task id"}`, http.StatusBadRequest)
		return
	}
	if taskID == "" {
		http.Error(w, `{"error":"task id is required"}`, http.StatusBadRequest)
		return
	}
	// No task has an id the store cannot hold; asking it would be an error.
	if !utf8.ValidString(taskID) || strings.ContainsRune(taskID, 0) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}

	if err := s.db.DeleteBenchmarkTaskConfig(r.Context(), taskID, benchmark.DefaultTaskConfigs()); err != nil {
		http.Error(w, `{"error":"failed to delete task"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// handleGetSystemPrompts returns all system prompts (tagging prompts) from the DB.
func (s *Server) handleGetSystemPrompts(w http.ResponseWriter, r *http.Request) {
	prompts, err := s.db.GetAllSystemPrompts()
	if err != nil {
		http.Error(w, `{"error":"failed to load system prompts"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(prompts)
}

// handleUpdateSystemPrompt updates the value of a single system prompt by key.
// Auth: admin (enforced by middleware)
func (s *Server) handleUpdateSystemPrompt(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]
	if key == "" {
		http.Error(w, `{"error":"key is required"}`, http.StatusBadRequest)
		return
	}

	var body struct {
		Value       string `json:"value"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if err := s.db.SetSystemPrompt(key, body.Value, body.Description); err != nil {
		http.Error(w, `{"error":"failed to save prompt"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
