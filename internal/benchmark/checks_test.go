package benchmark

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func judged(criteria []JudgeCriterion, checks ...Check) BenchmarkTaskConfig {
	return BenchmarkTaskConfig{TaskID: "own", ScoringMethod: string(ScoringLLMJudge), Prompt: "p", JudgeCriteria: criteria, Checks: checks}
}

func check(kind, value string) Check { return Check{Kind: kind, Value: CheckValue(value)} }

func weighted(c Check, w float64) Check {
	c.Weight = &w
	return c
}

func criterion(name string, w float64) JudgeCriterion {
	return JudgeCriterion{Name: name, Description: "d", Weight: &w}
}

func scoring(t *testing.T, c BenchmarkTaskConfig) *Scoring {
	t.Helper()
	s, err := NewScoring(c)
	require.NoError(t, err)
	return s
}

func TestCheckTable(t *testing.T) {
	type row struct {
		kind, value, answer string
		want                bool
	}
	rows := []row{
		{"contains", "ärger", "Viel ÄRGER heute", true},
		{"contains", "ÄRGER", "kein ärger", true},
		{"contains", "ärger", "Arger", false},
		{"contains", "ärger", "a\u0308rger", false}, // no normalisation
		{"contains", "ss", "Maß", false},            // simple folding only
		{"contains", "σ", "ΟΔΟΣ", true},
		{"contains", "ς", "Σ", true},
		{"contains", "x", "", false},
		{"contains", "ok", "\xff\xfe OK", true},
		{"contains", "\ufffd", "\xff", false},

		{"not_contains", "Über", "unter", true},
		{"not_contains", "Über", "darÜBER", false},
		{"not_contains", "x", "", true},

		{"equals", "Ja", " \n\tJa \u00a0\n", true},
		{"equals", "  Ja\n", "Ja", true},
		{"equals", "Ja", "ja", false},
		{"equals", "Ja", "Ja.", false},
		{"equals", "Ja", "", false},
		{"equals", "", " \n", true},
		{"equals", "a", "a\xff", false},

		{"max_words", "3", "eins zwei drei", true},
		{"max_words", "3", "eins\tzwei\ndrei\u00a0vier", false},
		{"max_words", "4", "eins\tzwei\ndrei\u00a0vier", true},
		{"max_words", "0", "", true},
		{"max_words", "0", "a", false},
		{"max_words", "1", "\xff\xfe", true},

		{"min_words", "3", "eins\r\nzwei\u00a0drei", true},
		{"min_words", "4", "eins\r\nzwei\u00a0drei", false},
		{"min_words", "2", " eins ", false},
		{"min_words", "1", "", false},
		{"min_words", "0", "", true},

		{"max_lines", "2", "a\nb", true},
		{"max_lines", "2", "a\n\n   \n\t\r\n\u00a0\nb\n", true},
		{"max_lines", "2", "a\r\nb\r\nc", false},
		{"max_lines", "1", "a\nb", false},
		{"max_lines", "0", "", true},
		{"max_lines", "0", "  \n ", true},
		{"max_lines", "0", "a", false},

		{"valid_json", "", " \n{\"a\": [1, null]}\n ", true},
		{"valid_json", "", "7", true},
		{"valid_json", "", "{} done", false},
		{"valid_json", "", "{}{}", false},
		{"valid_json", "", "```json\n{}\n```", false},
		{"valid_json", "", "{'a': 1}", false},
		{"valid_json", "", "", false},
		{"valid_json", "", "{}\xff", false},

		{"matches", `^\d{3}$`, "123", true},
		{"matches", `^\d{3}$`, "123\n", false}, // untrimmed
		{"matches", `b+`, "abbbc", true},
		{"matches", `(?i)über`, "ÜBER", true},
		{"matches", `über`, "ÜBER", false},
		{"matches", `a`, "", false},
		{"matches", `^$`, "", true},
		{"matches", `ok$`, "\xff ok", true},
	}
	kinds := map[string]bool{}
	for _, r := range rows {
		kinds[r.kind] = true
		s := scoring(t, judged(nil, check(r.kind, r.value)))
		assert.Equal(t, []bool{r.want}, s.CheckResults(r.answer), "%s %q on %q", r.kind, r.value, r.answer)
		got, err := s.Score(r.answer, nil)
		require.NoError(t, err)
		want := 0.0
		if r.want {
			want = 1.0
		}
		assert.Equal(t, want, got, "%s %q on %q", r.kind, r.value, r.answer)
	}
	assert.Len(t, kinds, 8)
}

func TestWeightedScore(t *testing.T) {
	cases := []struct {
		name   string
		task   BenchmarkTaskConfig
		answer string
		points []float64
		want   float64
	}{
		{"D3 example", judged([]JudgeCriterion{criterion("Correct", 3), criterion("Tone", 1)}, weighted(check("max_words", "5"), 1)), "a b", []float64{8, 4}, 0.76},
		{"absent weights", judged([]JudgeCriterion{{Name: "a"}, {Name: "b"}}, check("contains", "x"), check("contains", "y")), "x", []float64{10, 5}, 0.625},
		{"only checks", judged(nil, weighted(check("contains", "x"), 3), check("contains", "y")), "x", nil, 0.75},
		{"only criteria", judged([]JudgeCriterion{criterion("a", 10), criterion("b", 2.5)}), "", []float64{10, 0}, 0.8},
		{"fractional points", judged([]JudgeCriterion{{Name: "a"}}), "", []float64{7.5}, 0.75},
		{"real zero", judged([]JudgeCriterion{{Name: "a"}}), "", []float64{0}, 0},
		{"tiny alone", judged([]JudgeCriterion{criterion("a", 5e-324)}), "", []float64{7}, 0.7},
		{"tiny check alone", judged(nil, weighted(check("contains", "x"), 5e-324)), "x", nil, 1},
		{"tiny among tiny", judged([]JudgeCriterion{criterion("a", 5e-324), criterion("b", 5e-324)}), "", []float64{10, 5}, 0.75},
		{"tiny beside others", judged([]JudgeCriterion{criterion("a", 5e-324), criterion("b", 10)}, weighted(check("contains", "x"), 5e-324)), "x", []float64{10, 4}, 0.4},
		{"tiny with three times the weight", judged([]JudgeCriterion{criterion("a", 1.5e-323), criterion("b", 5e-324)}), "", []float64{10, 0}, 0.75},
	}
	for _, c := range cases {
		got, err := scoring(t, c.task).Score(c.answer, c.points)
		require.NoError(t, err, c.name)
		assert.InDelta(t, c.want, got, 1e-9, c.name)
		assert.GreaterOrEqual(t, got, 0.0, c.name)
		assert.LessOrEqual(t, got, 1.0, c.name)
	}
}

func TestNothingInventedScoring(t *testing.T) {
	const prompt = "p"
	expectation := "Short. No lists."
	blank := " \n\t"
	empty := ""
	own := []JudgeCriterion{{Name: "Tone", Description: "friendly"}}
	blanks := []JudgeCriterion{{}, {Name: " ", Description: "\n"}}
	added := []JudgeCriterion{{Name: "Expectation", Description: "How well the answer meets the expectation"}}
	builtin := defaultConfig(t, "instruction-exact-word")
	edited := builtin
	edited.Prompt += "!"
	with := func(c BenchmarkTaskConfig, change func(*BenchmarkTaskConfig)) BenchmarkTaskConfig {
		change(&c)
		return c
	}
	fixed := BenchmarkTaskConfig{TaskID: "own", Prompt: prompt, ScoringMethod: string(ScoringDeterministic), ExpectedAnswer: "Paris"}
	checks := []Check{check("contains", "x")}

	cases := []struct {
		name     string
		task     BenchmarkTaskConfig
		none     bool
		criteria []JudgeCriterion
		// answer and what it scores with all points 10
		answer string
		want   float64
	}{
		{name: "criteria", task: judged(own, checks...), criteria: own, answer: "y", want: 0.5},
		{name: "criteria and expectation", task: with(judged(own), func(c *BenchmarkTaskConfig) { c.Expectation = &expectation }), criteria: own, want: 1},
		{name: "blank criteria beside one", task: judged(append(slices.Clone(blanks), own...)), criteria: own, want: 1},
		{name: "expectation", task: with(judged(nil), func(c *BenchmarkTaskConfig) { c.Expectation = &expectation }), criteria: added, want: 1},
		{name: "expectation and blank criteria", task: with(judged(blanks, checks...), func(c *BenchmarkTaskConfig) { c.Expectation = &expectation }), criteria: added, answer: "y", want: 0.5},
		{name: "only checks", task: judged(nil, checks...), answer: "x", want: 1},
		{name: "only checks, blank expectation", task: with(judged(blanks, checks...), func(c *BenchmarkTaskConfig) { c.Expectation = &blank }), answer: "x", want: 1},
		{name: "fixed answer", task: fixed, answer: "in PARIS.", want: 1},
		{name: "fixed answer ignores the rest", task: with(fixed, func(c *BenchmarkTaskConfig) {
			c.JudgeCriteria, c.Checks, c.Expectation = own, checks, &expectation
		}), answer: "x", want: 0},
		{name: "built-in format", task: builtin, answer: " COMPLETE\n", want: 1},
		{name: "built-in format ignores criteria and expectation", task: with(builtin, func(c *BenchmarkTaskConfig) { c.JudgeCriteria, c.Expectation = own, &expectation }), answer: "no", want: 0},
		{name: "format with checks", task: with(builtin, func(c *BenchmarkTaskConfig) { c.Checks = checks }), answer: "x", want: 1},
		{name: "edited format with checks", task: with(edited, func(c *BenchmarkTaskConfig) { c.Checks = checks }), answer: "x", want: 1},

		{name: "nothing", task: judged(nil), none: true},
		{name: "only blank criteria", task: judged(blanks), none: true},
		{name: "empty expectation", task: with(judged(nil), func(c *BenchmarkTaskConfig) { c.Expectation = &empty }), none: true},
		{name: "blank expectation", task: with(judged(blanks), func(c *BenchmarkTaskConfig) { c.Expectation = &blank }), none: true},
		{name: "edited format without checks", task: with(edited, func(c *BenchmarkTaskConfig) { c.JudgeCriteria, c.Expectation = own, &expectation }), none: true},
		{name: "own format without checks", task: with(builtin, func(c *BenchmarkTaskConfig) { c.TaskID = "own" }), none: true},
		{name: "empty expected answer", task: with(fixed, func(c *BenchmarkTaskConfig) {
			c.ExpectedAnswer, c.JudgeCriteria, c.Checks, c.Expectation = "", own, checks, &expectation
		}), none: true},
		{name: "unknown method", task: with(judged(own, checks...), func(c *BenchmarkTaskConfig) { c.ScoringMethod = "vibes" }), none: true},
	}
	for _, c := range cases {
		before := c.task
		before.JudgeCriteria = slices.Clone(c.task.JudgeCriteria)
		before.Checks = slices.Clone(c.task.Checks)

		s, err := NewScoring(c.task)

		// The save agrees with what is scored by.
		in := c.task
		in.Enabled = true
		_, saveErr := PrepareSave(in, &c.task)
		if c.none {
			assert.ErrorIs(t, err, ErrNoYardstick, c.name)
			assert.Nil(t, s, c.name)
			assert.ErrorIs(t, saveErr, ErrNoYardstick, c.name)
		} else {
			require.NoError(t, err, c.name)
			assert.NoError(t, saveErr, c.name)
			assert.Equal(t, c.criteria, s.Criteria(), c.name)
			got, err := s.Score(c.answer, slices.Repeat([]float64{10}, len(c.criteria)))
			require.NoError(t, err, c.name)
			assert.InDelta(t, c.want, got, 1e-9, c.name)
		}
		assert.Equal(t, before, c.task, c.name)
	}
}

func defaultConfig(t *testing.T, id string) BenchmarkTaskConfig {
	t.Helper()
	for _, c := range DefaultTaskConfigs() {
		if c.TaskID == id {
			return c
		}
	}
	t.Fatalf("no built-in task %s", id)
	return BenchmarkTaskConfig{}
}

func TestBuiltinFormatRule(t *testing.T) {
	task := defaultConfig(t, "instruction-json-output")
	answer := `{"language":"Go","year":1}`
	score := func(c BenchmarkTaskConfig) float64 {
		got, err := scoring(t, c).Score(answer, nil)
		require.NoError(t, err)
		return got
	}
	assert.Equal(t, 0.5, score(task), "unedited: the built-in rule")

	task.Checks = []Check{check("valid_json", "")}
	assert.Equal(t, 1.0, score(task), "with a check: the check alone")

	task.Prompt = "Return JSON."
	assert.Equal(t, 1.0, score(task), "edited too: the check alone")

	assert.Equal(t, 0.5, score(defaultConfig(t, "instruction-json-output")), "reset: the built-in rule")
}

func TestCheckAgainstExpectationScore(t *testing.T) {
	expectation := "no heading"
	task := judged(nil, weighted(check("contains", "#"), 1))
	task.Expectation = &expectation
	want := judged(nil, weighted(check("contains", "#"), 1))
	want.Expectation = &expectation

	s := scoring(t, task)
	for _, answer := range []string{"a", "b", "c", "d", "e", "f"} {
		got, err := s.Score(answer, []float64{10})
		require.NoError(t, err)
		assert.Equal(t, 0.5, got)
	}
	assert.Equal(t, want, task)
	assert.Equal(t, "no heading", expectation)
}

func TestNoResultInsteadOfZero(t *testing.T) {
	two := judged([]JudgeCriterion{{Name: "a"}, {Name: "b"}}, check("contains", "x"))
	for name, points := range map[string][]float64{
		"none":         nil,
		"one missing":  {10},
		"one too many": {10, 10, 10},
		"below 0":      {10, -1},
		"above 10":     {10.5, 10},
		"NaN":          {math.NaN(), 10},
		"+Inf":         {math.Inf(1), 10},
		"-Inf":         {10, math.Inf(-1)},
	} {
		got, err := scoring(t, two).Score("x", points)
		assert.ErrorIs(t, err, ErrInvalidPoints, name)
		assert.Zero(t, got, name)
	}

	// Points that no criterion asked for.
	for _, c := range []BenchmarkTaskConfig{judged(nil, check("contains", "x")), defaultConfig(t, "factual-capital-france"), defaultConfig(t, "instruction-exact-word")} {
		_, err := scoring(t, c).Score("x", []float64{10})
		assert.ErrorIs(t, err, ErrInvalidPoints, c.TaskID)
	}

	// Nothing to score by.
	got, err := (&Scoring{}).Score("x", nil)
	assert.ErrorIs(t, err, ErrNoYardstick)
	assert.Zero(t, got)

	// A stored check or weight that cannot be evaluated is not "failed".
	for name, bad := range map[string]Check{
		"kind":    check("sounds_nice", "x"),
		"pattern": check("matches", "("),
		"size":    check("matches", strings.Repeat("a", 200)),
		"count":   check("max_words", "many"),
		"value":   check("contains", ""),
		"json":    check("valid_json", "x"),
		"weight":  weighted(check("contains", "x"), 0),
		"NaN":     weighted(check("contains", "x"), math.NaN()),
	} {
		s, err := NewScoring(judged([]JudgeCriterion{{Name: "a"}}, check("contains", "x"), bad))
		assert.ErrorIs(t, err, ErrInvalidCheck, name)
		assert.Nil(t, s, name)

		format := defaultConfig(t, "instruction-exact-word")
		format.Checks = []Check{bad}
		_, err = NewScoring(format)
		assert.ErrorIs(t, err, ErrInvalidCheck, "format task: "+name)
	}
	for _, w := range []float64{0, -1, 10.5, math.NaN(), math.Inf(1)} {
		s, err := NewScoring(judged([]JudgeCriterion{criterion("a", w)}))
		assert.ErrorIs(t, err, ErrInvalidWeight, "%v", w)
		assert.Nil(t, s)
	}
}

// The scoring keeps nothing of the task that a caller could change afterwards.
func TestScoringDoesNotShareItsTask(t *testing.T) {
	task := judged([]JudgeCriterion{criterion("a", 1), criterion("b", 1)}, weighted(check("contains", "x"), 2))
	s := scoring(t, task)
	*task.JudgeCriteria[0].Weight = 10
	*task.Checks[0].Weight = 10
	task.Checks[0].Value = "y"
	s.Criteria()[0].Name = "changed"

	got, err := s.Score("x", []float64{10, 0})
	require.NoError(t, err)
	assert.Equal(t, 0.75, got)
	assert.Equal(t, "a", s.Criteria()[0].Name)
}
