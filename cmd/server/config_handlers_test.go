package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"github.com/Izzetee/pipimink/internal/benchmark"
	"github.com/Izzetee/pipimink/internal/config"
	"github.com/Izzetee/pipimink/internal/database"
	"github.com/Izzetee/pipimink/internal/models"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/mock"
)

func (s *ServerTestSuite) TestHandleGetBenchmarkTasks() {
	cfgs := []benchmark.BenchmarkTaskConfig{
		{TaskID: "prime-check", Category: "coding", ScoringMethod: "deterministic"},
	}
	s.mockDB.On("GetBenchmarkTaskConfigs").Return(cfgs, nil)

	req, _ := http.NewRequest("GET", "/admin/benchmark-tasks", nil)
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusOK, s.recorder.Code)
}

func (s *ServerTestSuite) TestHandleUpsertBenchmarkTask() {
	s.mockDB.On("GetBenchmarkTaskConfigs").Return([]benchmark.BenchmarkTaskConfig{}, nil)
	s.mockDB.On("UpsertBenchmarkTaskConfig", mock.Anything).Return(nil)

	body, _ := json.Marshal(benchmark.BenchmarkTaskConfig{TaskID: "fizzbuzz", Category: "coding", ScoringMethod: "deterministic"})
	req, _ := http.NewRequest("POST", "/admin/benchmark-tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusOK, s.recorder.Code)
}

func (s *ServerTestSuite) TestHandleUpsertBenchmarkTask_Unauthorized() {
	body, _ := json.Marshal(benchmark.BenchmarkTaskConfig{TaskID: "fizzbuzz"})
	req, _ := http.NewRequest("POST", "/admin/benchmark-tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	// No API key
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusUnauthorized, s.recorder.Code)
}

func (s *ServerTestSuite) TestHandleUpsertBenchmarkTask_MissingTaskID() {
	body, _ := json.Marshal(benchmark.BenchmarkTaskConfig{TaskID: ""})
	req, _ := http.NewRequest("POST", "/admin/benchmark-tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusBadRequest, s.recorder.Code)
}

func (s *ServerTestSuite) TestHandleDeleteBenchmarkTask() {
	s.mockDB.On("DeleteBenchmarkTaskConfig", "prime-check", mock.Anything).Return(nil)

	req, _ := http.NewRequest("DELETE", "/admin/benchmark-tasks/prime-check", nil)
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusOK, s.recorder.Code)
}

func (s *ServerTestSuite) TestHandleGetSystemPrompts() {
	prompts := map[string]database.SystemPromptRow{
		"tagging_system": {Key: "tagging_system", Value: "Assess capabilities", Description: "System prompt"},
	}
	s.mockDB.On("GetAllSystemPrompts").Return(prompts, nil)

	req, _ := http.NewRequest("GET", "/admin/system-prompts", nil)
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusOK, s.recorder.Code)
}

func (s *ServerTestSuite) TestHandleUpdateSystemPrompt() {
	s.mockDB.On("SetSystemPrompt", "tagging_system", "new prompt", "updated").Return(nil)

	body, _ := json.Marshal(map[string]string{"value": "new prompt", "description": "updated"})
	req, _ := http.NewRequest("PUT", "/admin/system-prompts/tagging_system", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusOK, s.recorder.Code)
}

func (s *ServerTestSuite) TestHandleUpdateSystemPrompt_Unauthorized() {
	body, _ := json.Marshal(map[string]string{"value": "new prompt"})
	req, _ := http.NewRequest("PUT", "/admin/system-prompts/tagging_system", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	// No API key
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusUnauthorized, s.recorder.Code)
}

// saveTask posts body to the task save with the given stored tasks. It returns the status, the
// response body and what was handed to the store, nil when nothing was saved.
func (s *ServerTestSuite) saveTask(body string, stored ...benchmark.BenchmarkTaskConfig) (int, string, *benchmark.BenchmarkTaskConfig) {
	s.SetupTest()
	var saved *benchmark.BenchmarkTaskConfig
	s.mockDB.On("GetBenchmarkTaskConfigs").Return(stored, nil).Maybe()
	s.mockDB.On("UpsertBenchmarkTaskConfig", mock.Anything).Return(nil).Maybe().Run(func(args mock.Arguments) {
		cfg := args.Get(0).(benchmark.BenchmarkTaskConfig)
		saved = &cfg
	})
	recorder := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/benchmark-tasks", strings.NewReader(body))
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(recorder, req)
	return recorder.Code, strings.TrimSpace(recorder.Body.String()), saved
}

func taskJSON(cfg benchmark.BenchmarkTaskConfig) string {
	body, _ := json.Marshal(cfg)
	return string(body)
}

func ptr[T any](v T) *T { return &v }

func judgedTask(criteria ...benchmark.JudgeCriterion) benchmark.BenchmarkTaskConfig {
	return benchmark.BenchmarkTaskConfig{
		TaskID: "own", Category: "coding", Prompt: "p", ScoringMethod: "llm-judge",
		JudgeCriteria: criteria, Enabled: true,
	}
}

func storedWithNewFields() benchmark.BenchmarkTaskConfig {
	cfg := judgedTask(
		benchmark.JudgeCriterion{Name: "Correct", Description: "d", Weight: ptr(3.0)},
		benchmark.JudgeCriterion{Name: "Tone", Description: "t"},
	)
	cfg.Expectation = ptr("short")
	cfg.GoodExample = ptr("good")
	cfg.BadExample = ptr("bad")
	cfg.StripMarkdown = ptr(true)
	cfg.Checks = []benchmark.Check{{Kind: "max_words", Value: "10"}}
	return cfg
}

// The body the console of 0.8 sends: no new field, no weight.
const oldFormBody = `{"task_id":"own","category":"coding","prompt":"p","scoring_method":"llm-judge",
	"expected_answer":"","judge_criteria":[{"Name":"Tone","Description":"t"},{"Name":"Correct","Description":"changed"}],
	"judge_strictness":3,"enabled":false,"is_builtin":false,"updated_at":""}`

func (s *ServerTestSuite) TestUpsertBenchmarkTask_OldForm() {
	// null counts as missing (build note C5).
	withNulls := strings.Replace(oldFormBody, `"updated_at":""`,
		`"expectation":null,"good_example":null,"bad_example":null,"strip_markdown":null,"checks":null`, 1)
	for _, body := range []string{oldFormBody, withNulls} {
		code, _, saved := s.saveTask(body, storedWithNewFields())
		s.Require().Equal(http.StatusOK, code)
		s.Require().NotNil(saved)
		// nil keeps the stored value in the store.
		s.Nil(saved.Expectation)
		s.Nil(saved.GoodExample)
		s.Nil(saved.BadExample)
		s.Nil(saved.StripMarkdown)
		s.Nil(saved.Checks)
		s.Equal([]benchmark.JudgeCriterion{
			{Name: "Tone", Description: "t"},
			{Name: "Correct", Description: "changed", Weight: ptr(3.0)},
		}, saved.JudgeCriteria)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_ExplicitEmptyClears() {
	body := strings.Replace(oldFormBody, `"updated_at":""`,
		`"expectation":"","good_example":"","bad_example":"","strip_markdown":false,"checks":[]`, 1)
	code, _, saved := s.saveTask(body, storedWithNewFields())
	s.Require().Equal(http.StatusOK, code)
	s.Equal(ptr(""), saved.Expectation)
	s.Equal(ptr(""), saved.GoodExample)
	s.Equal(ptr(""), saved.BadExample)
	s.Equal(ptr(false), saved.StripMarkdown)
	s.Equal([]benchmark.Check{}, saved.Checks)
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_KeepsStoredSpellingOfCriteria() {
	s.Equal(`{"Name":"n","Description":"d"}`, func() string {
		b, _ := json.Marshal(benchmark.JudgeCriterion{Name: "n", Description: "d"})
		return string(b)
	}())
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_Limits() {
	crit := func(n int) []benchmark.JudgeCriterion {
		out := make([]benchmark.JudgeCriterion, n)
		for i := range out {
			out[i] = benchmark.JudgeCriterion{Name: fmt.Sprint(i), Description: "d"}
		}
		return out
	}
	// Umlauts: two bytes, one character.
	text := func(n int) string { return strings.Repeat("ü", n) }
	for name, set := range map[string]struct {
		limit int
		apply func(*benchmark.BenchmarkTaskConfig, int)
	}{
		"prompt":      {32000, func(c *benchmark.BenchmarkTaskConfig, n int) { c.Prompt = text(n) }},
		"expectation": {8000, func(c *benchmark.BenchmarkTaskConfig, n int) { c.Expectation = ptr(text(n)) }},
		"expected answer": {8000, func(c *benchmark.BenchmarkTaskConfig, n int) {
			c.ExpectedAnswer = text(n)
		}},
		"good example": {16000, func(c *benchmark.BenchmarkTaskConfig, n int) { c.GoodExample = ptr(text(n)) }},
		"bad example":  {16000, func(c *benchmark.BenchmarkTaskConfig, n int) { c.BadExample = ptr(text(n)) }},
		"criteria":     {20, func(c *benchmark.BenchmarkTaskConfig, n int) { c.JudgeCriteria = crit(n) }},
		"criterion name": {100, func(c *benchmark.BenchmarkTaskConfig, n int) {
			c.JudgeCriteria = []benchmark.JudgeCriterion{{Name: text(n)}}
		}},
		"criterion description": {2000, func(c *benchmark.BenchmarkTaskConfig, n int) {
			c.JudgeCriteria = []benchmark.JudgeCriterion{{Name: "n", Description: text(n)}}
		}},
	} {
		at, above := judgedTask(crit(1)...), judgedTask(crit(1)...)
		set.apply(&at, set.limit)
		set.apply(&above, set.limit+1)

		code, _, _ := s.saveTask(taskJSON(at))
		s.Equal(http.StatusOK, code, name+" at the limit")

		code, body, saved := s.saveTask(taskJSON(above))
		s.Equal(http.StatusBadRequest, code, name+" above the limit")
		s.Equal(`{"error":"task_too_large"}`, body, name)
		s.Nil(saved, name)

		// A stored value above its limit may be repeated, not replaced by another too large one.
		code, _, _ = s.saveTask(taskJSON(above), above)
		s.Equal(http.StatusOK, code, name+" repeated")

		other := judgedTask(crit(1)...)
		set.apply(&other, set.limit+2)
		if name != "criteria" {
			other = judgedTask(crit(1)...)
			set.apply(&other, set.limit+1)
			other = replaceUmlauts(other)
		}
		code, _, saved = s.saveTask(taskJSON(other), above)
		s.Equal(http.StatusBadRequest, code, name+" changed")
		s.Nil(saved, name)
	}
}

// replaceUmlauts changes every long text without changing its length.
func replaceUmlauts(cfg benchmark.BenchmarkTaskConfig) benchmark.BenchmarkTaskConfig {
	var out benchmark.BenchmarkTaskConfig
	_ = json.Unmarshal([]byte(strings.ReplaceAll(taskJSON(cfg), "ü", "ö")), &out)
	return out
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_LargeStoredTaskChangedElsewhere() {
	stored := judgedTask(benchmark.JudgeCriterion{Name: "n"})
	stored.Prompt = strings.Repeat("ü", 40000)
	changed := stored
	changed.Expectation = ptr("new")
	code, _, _ := s.saveTask(taskJSON(changed), stored)
	s.Equal(http.StatusOK, code)
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_BodyLimit() {
	cfg := judgedTask(benchmark.JudgeCriterion{Name: "n"})
	body := taskJSON(cfg)
	code, _, _ := s.saveTask(body + strings.Repeat(" ", 1<<20-len(body)))
	s.Equal(http.StatusOK, code)
	code, resp, saved := s.saveTask(body + strings.Repeat(" ", 1<<20-len(body)+1))
	s.Equal(http.StatusRequestEntityTooLarge, code)
	s.Equal(`{"error":"task_too_large"}`, resp)
	s.Nil(saved)
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_DuplicateCriterion() {
	code, body, saved := s.saveTask(taskJSON(judgedTask(
		benchmark.JudgeCriterion{Name: "n", Description: "a"}, benchmark.JudgeCriterion{Name: "n", Description: "b"})))
	s.Equal(http.StatusBadRequest, code)
	s.Equal(`{"error":"duplicate_criterion"}`, body)
	s.Nil(saved)
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_CriterionWeight() {
	for weight, want := range map[float64]int{0.001: 200, 10: 200, 0: 400, -1: 400, 10.001: 400} {
		code, body, _ := s.saveTask(taskJSON(judgedTask(benchmark.JudgeCriterion{Name: "n", Weight: ptr(weight)})))
		s.Equal(want, code, weight)
		if want != 200 {
			s.Equal(`{"error":"invalid_weight"}`, body)
		}
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_Checks() {
	save := func(checks string) (int, string) {
		code, body, _ := s.saveTask(`{"task_id":"own","category":"coding","prompt":"p",
			"scoring_method":"llm-judge","checks":` + checks + `}`)
		return code, body
	}
	long := func(n int) string { return strings.Repeat("ü", n) }
	valid := []string{
		`[{"kind":"contains","value":"a"}]`,
		`[{"kind":"not_contains","value":"` + long(1000) + `","weight":10}]`,
		`[{"kind":"equals","value":"a","weight":0.5}]`,
		`[{"kind":"max_words","value":0}]`,
		`[{"kind":"min_words","value":"100000"}]`,
		`[{"kind":"max_lines","value":100000}]`,
		`[{"kind":"valid_json","value":""}]`,
		`[{"kind":"matches","value":"[` + long(498) + `]"}]`,
		`[` + strings.Repeat(`{"kind":"contains","value":"a"},`, 9) + `{"kind":"contains","value":"a"}]`,
	}
	for _, checks := range valid {
		code, _ := save(checks)
		s.Equal(http.StatusOK, code, checks)
	}
	invalid := []string{
		`[{"kind":"unknown","value":"a"}]`,
		`[{"value":"a"}]`,
		`[{"kind":"contains"}]`,
		`[{"kind":"contains","value":""}]`,
		`[{"kind":"not_contains","value":"` + long(1001) + `"}]`,
		`[{"kind":"max_words"}]`,
		`[{"kind":"max_words","value":-1}]`,
		`[{"kind":"min_words","value":100001}]`,
		`[{"kind":"max_lines","value":1.5}]`,
		`[{"kind":"max_lines","value":"+1"}]`,
		`[{"kind":"matches","value":"("}]`,
		`[{"kind":"matches","value":"[` + long(499) + `]"}]`,
		`[{"kind":"contains","value":"a","weight":0}]`,
		`[{"kind":"contains","value":"a","weight":-1}]`,
		`[{"kind":"contains","value":"a","weight":10.5}]`,
		`[` + strings.Repeat(`{"kind":"contains","value":"a"},`, 10) + `{"kind":"contains","value":"a"}]`,
	}
	for _, checks := range invalid {
		code, body := save(checks)
		s.Equal(http.StatusBadRequest, code, checks)
		s.Equal(`{"error":"invalid_check"}`, body, checks)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_Yardstick() {
	format := func(id, prompt string, checks ...benchmark.Check) benchmark.BenchmarkTaskConfig {
		return benchmark.BenchmarkTaskConfig{TaskID: id, Category: "instruction-following", Prompt: prompt,
			ScoringMethod: "format", Checks: checks}
	}
	var builtin benchmark.BenchmarkTaskConfig
	for _, c := range benchmark.DefaultTaskConfigs() {
		if c.ScoringMethod == "format" {
			builtin = c
			break
		}
	}
	check := benchmark.Check{Kind: "valid_json"}
	withExpectation := judgedTask()
	withExpectation.Expectation = ptr("short")
	onlyChecks := judgedTask()
	onlyChecks.Checks = []benchmark.Check{check}
	emptied := judgedTask()
	emptied.Expectation, emptied.Checks = ptr(""), []benchmark.Check{}
	fixed := benchmark.BenchmarkTaskConfig{TaskID: "own", Category: "coding", Prompt: "p",
		ScoringMethod: "deterministic", Checks: []benchmark.Check{check}}
	unknown := fixed
	unknown.ScoringMethod, unknown.ExpectedAnswer = "other", "a"

	for name, c := range map[string]struct {
		save   benchmark.BenchmarkTaskConfig
		stored []benchmark.BenchmarkTaskConfig
		ok     bool
	}{
		"criteria":                      {save: judgedTask(benchmark.JudgeCriterion{Name: "n"}), ok: true},
		"expectation only":              {save: withExpectation, ok: true},
		"checks only":                   {save: onlyChecks, ok: true},
		"kept expectation":              {save: judgedTask(), stored: []benchmark.BenchmarkTaskConfig{withExpectation}, ok: true},
		"kept checks":                   {save: judgedTask(), stored: []benchmark.BenchmarkTaskConfig{onlyChecks}, ok: true},
		"nothing":                       {save: judgedTask()},
		"everything cleared":            {save: emptied, stored: []benchmark.BenchmarkTaskConfig{storedWithNewFields()}},
		"fixed answer without one":      {save: fixed},
		"built-in format, unedited":     {save: format(builtin.TaskID, builtin.Prompt), ok: true},
		"built-in format, edited":       {save: format(builtin.TaskID, builtin.Prompt+" ")},
		"built-in format, edited+check": {save: format(builtin.TaskID, "mine", check), ok: true},
		"own format":                    {save: format("own", builtin.Prompt)},
		"own format with check":         {save: format("own", "p", check), ok: true},
		"unknown method":                {save: unknown},
	} {
		c.save.Enabled = false
		code, _, saved := s.saveTask(taskJSON(c.save), c.stored...)
		s.Equal(http.StatusOK, code, name+" switched off")
		s.NotNil(saved, name+" switched off")

		c.save.Enabled = true
		code, body, saved := s.saveTask(taskJSON(c.save), c.stored...)
		if c.ok {
			s.Equal(http.StatusOK, code, name)
			continue
		}
		s.Equal(http.StatusBadRequest, code, name)
		s.Equal(`{"error":"no_yardstick"}`, body, name)
		s.Nil(saved, name)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_StoreReadFails() {
	s.mockDB.On("GetBenchmarkTaskConfigs").Return([]benchmark.BenchmarkTaskConfig(nil), errors.New("down"))
	req, _ := http.NewRequest("POST", "/admin/benchmark-tasks", strings.NewReader(taskJSON(judgedTask())))
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)
	s.Equal(http.StatusInternalServerError, s.recorder.Code)
	s.mockDB.AssertNotCalled(s.T(), "UpsertBenchmarkTaskConfig", mock.Anything)
}

// Build note C3: the present runner scores by nothing the operator did not write.
func (s *ServerTestSuite) TestLoadBenchmarkTasks_LeavesOutTasksWithoutYardstick() {
	var builtinFormat []benchmark.BenchmarkTaskConfig
	for _, c := range benchmark.DefaultTaskConfigs() {
		if c.ScoringMethod == "format" {
			builtinFormat = append(builtinFormat, c)
		}
	}
	s.Require().GreaterOrEqual(len(builtinFormat), 3)

	kept := []benchmark.BenchmarkTaskConfig{
		builtinFormat[0],
		judgedTask(benchmark.JudgeCriterion{Name: "n"}),
		{TaskID: "fixed", ScoringMethod: "deterministic", ExpectedAnswer: "a", Enabled: true},
	}
	// Expectation, weights and checks have no effect on a judged task here.
	kept[1].TaskID, kept[1].Checks = "judged", []benchmark.Check{{Kind: "valid_json"}}

	edited, checked := builtinFormat[1], builtinFormat[2]
	edited.Prompt = "SECRET-TEXT"
	checked.Checks = []benchmark.Check{{Kind: "valid_json"}}
	onlyExpectation := judgedTask()
	onlyExpectation.TaskID, onlyExpectation.Expectation, onlyExpectation.Prompt = "judged-bare", ptr("SECRET-TEXT"), "SECRET-TEXT"
	out := []benchmark.BenchmarkTaskConfig{
		edited, checked, onlyExpectation,
		{TaskID: "own-format", ScoringMethod: "format", Prompt: "SECRET-TEXT", Enabled: true},
		{TaskID: "fixed-empty", ScoringMethod: "deterministic", Prompt: "SECRET-TEXT", Enabled: true},
		{TaskID: "other-method", ScoringMethod: "other", Prompt: "SECRET-TEXT", ExpectedAnswer: "a", Enabled: true},
		{TaskID: "line\nbreak", ScoringMethod: "deterministic", Enabled: true},
	}
	disabled := benchmark.BenchmarkTaskConfig{TaskID: "switched-off", ScoringMethod: "deterministic"}

	all := append(append([]benchmark.BenchmarkTaskConfig{disabled}, kept...), out...)
	s.mockDB.On("GetBenchmarkTaskConfigs").Return(all, nil)
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	tasks := s.server.loadBenchmarkTasksFromDB()

	// The validator functions are not comparable, so compare what identifies a task.
	ids := func(tasks []benchmark.Task) (ids []string) {
		for _, t := range tasks {
			ids = append(ids, t.ID)
		}
		return ids
	}
	s.Equal([]string{"instruction-exact-word", "judged", "fixed"}, ids(tasks))
	s.NotNil(tasks[0].FormatValidator)
	s.NotContains(logs.String(), "SECRET-TEXT")
	s.NotContains(logs.String(), "switched-off")
	for _, c := range out {
		line := fmt.Sprintf("benchmark: task without yardstick left out: %q\n", c.TaskID)
		s.Equal(1, strings.Count(logs.String(), line), c.TaskID)
	}
	s.Equal(len(out), strings.Count(logs.String(), "left out"))
}

// With every task left out the runner must not fall back to the built-in ones.
func (s *ServerTestSuite) TestLoadBenchmarkTasks_AllLeftOut() {
	s.mockDB.On("GetBenchmarkTaskConfigs").Return([]benchmark.BenchmarkTaskConfig{
		{TaskID: "fixed-empty", ScoringMethod: "deterministic", Enabled: true},
	}, nil)
	tasks := s.server.loadBenchmarkTasksFromDB()
	s.NotNil(tasks)
	s.Empty(tasks)
}

// Neither a store error nor an empty table brings in the built-in tasks.
func (s *ServerTestSuite) TestLoadBenchmarkTasks_NoFallback() {
	for name, c := range map[string]struct {
		cfgs []benchmark.BenchmarkTaskConfig
		err  error
	}{
		"store error": {err: errors.New("down")},
		"empty":       {cfgs: []benchmark.BenchmarkTaskConfig{}},
	} {
		s.SetupTest()
		s.mockDB.On("GetBenchmarkTaskConfigs").Return(c.cfgs, c.err)
		var logs bytes.Buffer
		log.SetOutput(&logs)
		tasks := s.server.loadBenchmarkTasksFromDB()
		log.SetOutput(os.Stderr)
		s.NotNil(tasks, name)
		s.Empty(tasks, name)
		s.Contains(logs.String(), "measuring nothing", name)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_ValueTypes() {
	save := func(checks string) (int, string) {
		code, body, _ := s.saveTask(`{"task_id":"own","category":"coding","prompt":"p",
			"scoring_method":"llm-judge","enabled":true,"checks":` + checks + `}`)
		return code, body
	}
	for _, checks := range []string{
		`[{"kind":"equals","value":""}]`,
		`[{"kind":"valid_json","value":""}]`,
		`[{"kind":"valid_json"}]`,
		`[{"kind":"valid_json","value":null}]`,
		`[{"kind":"max_words","value":"7"}]`,
		`[{"kind":"max_words","value":7}]`,
	} {
		code, _ := save(checks)
		s.Equal(http.StatusOK, code, checks)
	}
	for _, checks := range []string{
		`[{"kind":"equals"}]`,
		`[{"kind":"equals","value":null}]`,
		`[{"kind":"contains"}]`,
		`[{"kind":"max_words","value":null}]`,
		`[{"kind":"contains","value":""}]`,
		`[{"kind":"valid_json","value":"a"}]`,
		`[{"kind":"contains","value":5}]`,
		`[{"kind":"not_contains","value":true}]`,
		`[{"kind":"equals","value":1}]`,
		`[{"kind":"matches","value":1}]`,
		`[{"kind":"valid_json","value":1}]`,
		`[{"kind":"max_words","value":true}]`,
		`[{"kind":"max_words","value":[1]}]`,
		`[{"kind":"max_words","value":""}]`,
		`[{"kind":"max_words","value":"1.0"}]`,
		`[{"kind":"max_words","value":1e3}]`,
		`[{"kind":1,"value":"a"}]`,
		`[{"kind":"contains","value":"a","weight":"1"}]`,
		`["contains"]`,
		`[null]`,
		`{"kind":"contains","value":"a"}`,
		`"contains"`,
	} {
		code, body := save(checks)
		s.Equal(http.StatusBadRequest, code, checks)
		s.Equal(`{"error":"invalid_check"}`, body, checks)
	}
}

// The limit is the size of the compiled program: a literal of n characters has n+2 instructions.
func (s *ServerTestSuite) TestUpsertBenchmarkTask_PatternSize() {
	for length, want := range map[int]int{148: http.StatusOK, 149: http.StatusBadRequest} {
		cfg := judgedTask()
		cfg.Checks = []benchmark.Check{{Kind: "matches", Value: benchmark.CheckValue(strings.Repeat("a", length))}}
		code, body, _ := s.saveTask(taskJSON(cfg))
		s.Equal(want, code, length)
		if want != http.StatusOK {
			s.Equal(`{"error":"invalid_check"}`, body)
		}
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_DescriptionOverLimit() {
	long := strings.Repeat("ü", 2001)
	stored := judgedTask(
		benchmark.JudgeCriterion{Name: "a", Description: long},
		benchmark.JudgeCriterion{Name: "b", Description: "short"},
	)
	code, _, _ := s.saveTask(taskJSON(stored), stored)
	s.Equal(http.StatusOK, code)
	for _, criteria := range [][]benchmark.JudgeCriterion{
		{{Name: "a", Description: long}, {Name: "b", Description: long}},
		{{Name: "c", Description: long}},
	} {
		code, body, saved := s.saveTask(taskJSON(judgedTask(criteria...)), stored)
		s.Equal(http.StatusBadRequest, code)
		s.Equal(`{"error":"task_too_large"}`, body)
		s.Nil(saved)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_NUL() {
	for name, set := range map[string]func(*benchmark.BenchmarkTaskConfig, string){
		"task_id":               func(c *benchmark.BenchmarkTaskConfig, v string) { c.TaskID = v },
		"category":              func(c *benchmark.BenchmarkTaskConfig, v string) { c.Category = v },
		"prompt":                func(c *benchmark.BenchmarkTaskConfig, v string) { c.Prompt = v },
		"scoring_method":        func(c *benchmark.BenchmarkTaskConfig, v string) { c.ScoringMethod = v },
		"expected_answer":       func(c *benchmark.BenchmarkTaskConfig, v string) { c.ExpectedAnswer = v },
		"expectation":           func(c *benchmark.BenchmarkTaskConfig, v string) { c.Expectation = &v },
		"good_example":          func(c *benchmark.BenchmarkTaskConfig, v string) { c.GoodExample = &v },
		"bad_example":           func(c *benchmark.BenchmarkTaskConfig, v string) { c.BadExample = &v },
		"criterion name":        func(c *benchmark.BenchmarkTaskConfig, v string) { c.JudgeCriteria[0].Name = v },
		"criterion description": func(c *benchmark.BenchmarkTaskConfig, v string) { c.JudgeCriteria[0].Description = v },
		"check kind": func(c *benchmark.BenchmarkTaskConfig, v string) {
			c.Checks = []benchmark.Check{{Kind: v, Value: "a"}}
		},
		"check value": func(c *benchmark.BenchmarkTaskConfig, v string) {
			c.Checks = []benchmark.Check{{Kind: "contains", Value: benchmark.CheckValue(v)}}
		},
	} {
		cfg := judgedTask(benchmark.JudgeCriterion{Name: "n"})
		cfg.Enabled = false
		set(&cfg, "a\x00b")
		code, body, saved := s.saveTask(taskJSON(cfg))
		s.Equal(http.StatusBadRequest, code, name)
		s.Equal(`{"error":"invalid_text"}`, body, name)
		s.Nil(saved, name)
		s.mockDB.AssertNotCalled(s.T(), "GetBenchmarkTaskConfigs")
	}
}

// What a save stores and the API returns is accepted unchanged by the next save.
func (s *ServerTestSuite) TestUpsertBenchmarkTask_CheckRoundTrip() {
	for check, value := range map[string]string{
		`{"kind":"contains","value":"a"}`:            "a",
		`{"kind":"not_contains","value":"a"}`:        "a",
		`{"kind":"equals","value":""}`:               "",
		`{"kind":"max_words","value":7}`:             "7",
		`{"kind":"min_words","value":"0"}`:           "0",
		`{"kind":"max_lines","value":3}`:             "3",
		`{"kind":"matches","value":"a+"}`:            "a+",
		`{"kind":"valid_json"}`:                      "",
		`{"kind":"valid_json","value":null}`:         "",
		`{"kind":"valid_json","value":""}`:           "",
		`{"kind":"contains","value":"a","weight":2}`: "a",
	} {
		code, body, saved := s.saveTask(`{"task_id":"own","category":"coding","prompt":"p",
			"scoring_method":"llm-judge","enabled":true,"checks":[` + check + `]}`)
		s.Require().Equal(http.StatusOK, code, check+" "+body)
		s.Require().Len(saved.Checks, 1, check)
		s.Equal(value, string(saved.Checks[0].Value), check)

		read := taskJSON(*saved)
		s.Contains(read, `"value":`, check)
		code, body, again := s.saveTask(read, *saved)
		s.Require().Equal(http.StatusOK, code, check+" "+body)
		s.Equal(saved.Checks, again.Checks, check)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_TaskID() {
	long := strings.Repeat("ü", 201)
	for name, c := range map[string]struct {
		id     string
		stored bool
		ok     bool
	}{
		"at the limit":      {id: strings.Repeat("ü", 200), ok: true},
		"too long":          {id: long},
		"line break":        {id: "a\nb"},
		"delete character":  {id: "a\x7fb"},
		"line separator":    {id: "a\u2028b"},
		"no-break space":    {id: "a\u00a0b"},
		"zero width space":  {id: "a\u200bb"},
		"private use":       {id: "a\ue000b"},
		"dot":               {id: "."},
		"two dots":          {id: ".."},
		"three dots":        {id: "...", ok: true},
		"stored dot":        {id: ".", stored: true, ok: true},
		"stored two dots":   {id: "..", stored: true, ok: true},
		"spaces and umlaut": {id: "my pr\u00fcfung / 100%", ok: true},
		"stored separator":  {id: "a\u2028b", stored: true, ok: true},
		"stored long id":    {id: long, stored: true, ok: true},
		"stored control id": {id: "a\nb", stored: true, ok: true},
	} {
		cfg := judgedTask(benchmark.JudgeCriterion{Name: "n"})
		cfg.TaskID = c.id
		var stored []benchmark.BenchmarkTaskConfig
		if c.stored {
			stored = append(stored, cfg)
		}
		code, body, saved := s.saveTask(taskJSON(cfg), stored...)
		if c.ok {
			s.Equal(http.StatusOK, code, name)
			s.NotNil(saved, name)
			continue
		}
		s.Equal(http.StatusBadRequest, code, name)
		s.Equal(`{"error":"invalid_task_id"}`, body, name)
		s.Nil(saved, name)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_LogShortensID() {
	s.mockDB.On("GetBenchmarkTaskConfigs").Return([]benchmark.BenchmarkTaskConfig(nil), errors.New("down"))
	cfg := judgedTask(benchmark.JudgeCriterion{Name: "n"})
	cfg.TaskID = strings.Repeat("a", 5000)
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	req, _ := http.NewRequest("POST", "/admin/benchmark-tasks", strings.NewReader(taskJSON(cfg)))
	req.Header.Set("X-API-Key", "test-admin-key")
	s.server.GetRouter().ServeHTTP(s.recorder, req)

	s.Equal(http.StatusInternalServerError, s.recorder.Code)
	s.Contains(logs.String(), `"`+strings.Repeat("a", 200)+`"`)
	s.NotContains(logs.String(), strings.Repeat("a", 201))
}

// A save and a delete end with their request.
func (s *ServerTestSuite) TestBenchmarkTaskChanges_UseRequestContext() {
	s.mockDB.On("GetBenchmarkTaskConfigs").Return([]benchmark.BenchmarkTaskConfig(nil), nil)
	s.mockDB.On("UpsertBenchmarkTaskConfig", mock.Anything).Return(nil)
	s.mockDB.On("DeleteBenchmarkTaskConfig", "own", mock.Anything).Return(nil)
	for _, req := range []*http.Request{
		httptest.NewRequest("POST", "/admin/benchmark-tasks", strings.NewReader(taskJSON(judgedTask(benchmark.JudgeCriterion{Name: "n"})))),
		httptest.NewRequest("DELETE", "/admin/benchmark-tasks/own", nil),
	} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		req.Header.Set("X-API-Key", "test-admin-key")
		s.mockDB.taskCtx = nil
		s.server.GetRouter().ServeHTTP(httptest.NewRecorder(), req.WithContext(ctx))
		s.Require().NotNil(s.mockDB.taskCtx, req.Method)
		s.Error(s.mockDB.taskCtx.Err(), req.Method)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_NullCriterion() {
	for _, enabled := range []bool{true, false} {
		body := fmt.Sprintf(`{"task_id":"own","category":"coding","prompt":"p","scoring_method":"llm-judge",
			"judge_criteria":[{"Name":"n","Description":"d"},null],"enabled":%t}`, enabled)
		code, response, saved := s.saveTask(body)
		s.Equal(http.StatusBadRequest, code, enabled)
		s.Equal(`{"error":"invalid_criterion"}`, response, enabled)
		s.Nil(saved, enabled)
	}
}

func (s *ServerTestSuite) TestUpsertBenchmarkTask_EmptyCriterion() {
	empty := benchmark.JudgeCriterion{Name: " ", Description: "\n\t"}
	blank := benchmark.JudgeCriterion{}
	code, response, saved := s.saveTask(taskJSON(judgedTask(blank)))
	s.Equal(http.StatusBadRequest, code)
	s.Equal(`{"error":"no_yardstick"}`, response)
	s.Nil(saved)

	// Stored and saved again unchanged, also more than one of them.
	cfg := judgedTask(empty, blank, blank)
	cfg.Enabled = false
	code, response, saved = s.saveTask(taskJSON(cfg))
	s.Require().Equal(http.StatusOK, code, response)
	s.Equal(cfg.JudgeCriteria, saved.JudgeCriteria)
	code, response, again := s.saveTask(taskJSON(*saved), *saved)
	s.Require().Equal(http.StatusOK, code, response)
	s.Equal(cfg.JudgeCriteria, again.JudgeCriteria)
}

// The present runner neither judges nor scores an empty criterion.
func (s *ServerTestSuite) TestBenchmarkRunner_EmptyCriterion() {
	var judged []string
	judge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		judged = append(judged, string(body))
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"scores\":{\"Real\":8},\"reason\":\"r\"}"}}]}`))
	}))
	defer judge.Close()
	cfg := &config.Config{ModelSelectionProvider: "stub", ModelSelectionModel: "judge",
		Providers: []config.ProviderConfig{{Name: "stub", BaseURL: judge.URL}}}
	answers := 0
	chat := func(models.ModelInfo, string, []map[string]interface{}) (string, error) {
		answers++
		return "answer", nil
	}
	run := func(criteria ...benchmark.JudgeCriterion) {
		s.SetupTest()
		s.mockDB.On("GetBenchmarkTaskConfigs").Return([]benchmark.BenchmarkTaskConfig{judgedTask(criteria...)}, nil)
		s.mockDB.On("SaveBenchmarkResult", "m", mock.Anything, "coding", "own", 0.8,
			mock.Anything, "judge", "answer").Return(nil).Maybe()
		suite := benchmark.NewSuite(s.mockDB, cfg, chat).WithTasks(s.server.loadBenchmarkTasksFromDB())
		s.Require().NoError(suite.RunForModel(context.Background(), "m", models.ModelInfo{}, ""))
	}
	empty := benchmark.JudgeCriterion{Name: " ", Description: "\n"}

	run(empty)
	s.Zero(answers)
	s.Empty(judged)
	s.mockDB.AssertNotCalled(s.T(), "SaveBenchmarkResult")

	run(empty, benchmark.JudgeCriterion{Name: "Real", Description: "d"}, benchmark.JudgeCriterion{})
	s.Require().Len(judged, 1)
	s.Contains(judged[0], "1. Real: d")
	s.NotContains(judged[0], "2. ")
	s.mockDB.AssertNumberOfCalls(s.T(), "SaveBenchmarkResult", 1)
}

func (s *ServerTestSuite) TestDeleteBenchmarkTask_InvalidEscape() {
	req := mux.SetURLVars(httptest.NewRequest("DELETE", "/admin/benchmark-tasks/x", nil), map[string]string{"id": "%zz"})
	s.server.handleDeleteBenchmarkTask(s.recorder, req)
	s.Equal(http.StatusBadRequest, s.recorder.Code)
	s.mockDB.AssertNotCalled(s.T(), "DeleteBenchmarkTaskConfig", mock.Anything, mock.Anything)
}

// Blank criteria share a name, so an omitted weight is matched by occurrence.
func (s *ServerTestSuite) TestUpsertBenchmarkTask_BlankWeights() {
	blank := func(w *float64) benchmark.JudgeCriterion { return benchmark.JudgeCriterion{Weight: w} }
	real := func(w *float64) benchmark.JudgeCriterion {
		return benchmark.JudgeCriterion{Name: "n", Description: "d", Weight: w}
	}
	stored := judgedTask(blank(ptr(2.0)), real(ptr(5.0)), blank(ptr(7.0)))
	for name, c := range map[string]struct{ in, want []benchmark.JudgeCriterion }{
		"unchanged": {
			in:   []benchmark.JudgeCriterion{blank(nil), real(nil), blank(nil)},
			want: stored.JudgeCriteria,
		},
		"one more": {
			in:   []benchmark.JudgeCriterion{blank(nil), real(nil), blank(nil), blank(nil)},
			want: []benchmark.JudgeCriterion{blank(ptr(2.0)), real(ptr(5.0)), blank(ptr(7.0)), blank(nil)},
		},
		"explicit": {
			in:   []benchmark.JudgeCriterion{blank(ptr(3.0)), real(nil), blank(nil)},
			want: []benchmark.JudgeCriterion{blank(ptr(3.0)), real(ptr(5.0)), blank(ptr(7.0))},
		},
	} {
		old := stored
		old.Enabled = false
		cfg := old
		cfg.JudgeCriteria = c.in
		code, body, saved := s.saveTask(taskJSON(cfg), old)
		s.Require().Equal(http.StatusOK, code, name+" "+body)
		s.Equal(c.want, saved.JudgeCriteria, name)
	}
}
