package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"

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
// @Description  Creates or updates a task. A missing or null field among expectation, good_example, bad_example, strip_markdown and checks keeps the stored value; an empty string, empty list or false clears it. A criterion without Weight keeps the weight of the stored criterion of that name.
// @Description  A check has a kind (contains, not_contains, equals, max_words, min_words, max_lines, valid_json, matches), a value and an optional weight above 0 to 10. This check counts exactly as written, even if it contradicts your expectation.
// @Description  Limits in characters: prompt 32000, expectation and expected answer 8000, each example 16000; at most 20 criteria (name 100, description 2000) and 10 checks. A stored value above its limit may be repeated unchanged.
// @Description  Error codes: task_too_large, duplicate_criterion, invalid_weight (criterion), invalid_check, no_yardstick (nothing to score the task by, also when the save only switches it off).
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
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}
	if cfg.TaskID == "" {
		http.Error(w, `{"error":"task_id is required"}`, http.StatusBadRequest)
		return
	}

	cfgs, err := s.db.GetBenchmarkTaskConfigs()
	if err != nil {
		http.Error(w, `{"error":"failed to load benchmark tasks"}`, http.StatusInternalServerError)
		return
	}
	var stored *benchmark.BenchmarkTaskConfig
	if i := slices.IndexFunc(cfgs, func(c benchmark.BenchmarkTaskConfig) bool { return c.TaskID == cfg.TaskID }); i >= 0 {
		stored = &cfgs[i]
	}
	cfg, err = benchmark.PrepareSave(cfg, stored)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	if err := s.db.UpsertBenchmarkTaskConfig(cfg); err != nil {
		http.Error(w, `{"error":"failed to save task"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// handleDeleteBenchmarkTask deletes a task config (builtin tasks are reset to defaults).
// Auth: admin (enforced by middleware)
func (s *Server) handleDeleteBenchmarkTask(w http.ResponseWriter, r *http.Request) {
	taskID := mux.Vars(r)["id"]
	if taskID == "" {
		http.Error(w, `{"error":"task id is required"}`, http.StatusBadRequest)
		return
	}

	if err := s.db.DeleteBenchmarkTaskConfig(taskID, benchmark.DefaultTaskConfigs()); err != nil {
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
