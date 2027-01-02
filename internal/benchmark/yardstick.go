package benchmark

import "strings"

// A yardstick is what the operator wrote for a task to be scored by (design D3 of benchmark-v2).

// builtinFormatPrompt tells whether a task is the built-in format task of that id with its prompt unedited.
func builtinFormatPrompt(id, prompt string) bool {
	for _, t := range registeredTasks {
		if t.ID == id && t.ScoringMethod == ScoringFormat && t.FormatValidator != nil {
			return t.Prompt == prompt
		}
	}
	return false
}

// The one criterion of a judged task that has only an expectation (design D3).
const (
	expectationCriterion   = "Expectation"
	expectationDescription = "How well the answer meets the expectation"
)

// yardstick is what a task is scored by. Only what the operator wrote, or the built-in rule of a
// format task he left as it was. The zero value scores nothing.
type yardstick struct {
	criteria []JudgeCriterion // rated by a judge
	checks   []Check          // decided by code
	expected string           // the answer of a fixed-answer task
	rule     func(string) float64
}

// yardstickOf is the one place that decides what a task is scored by (table of design D3). A blank
// criterion or expectation says nothing and never counts.
func yardstickOf(c BenchmarkTaskConfig) yardstick {
	switch ScoringMethod(c.ScoringMethod) {
	case ScoringLLMJudge:
		criteria := usableCriteria(c.JudgeCriteria)
		if criteria == nil && c.Expectation != nil && strings.TrimSpace(*c.Expectation) != "" {
			criteria = []JudgeCriterion{{Name: expectationCriterion, Description: expectationDescription}}
		}
		return yardstick{criteria: criteria, checks: c.Checks}
	case ScoringDeterministic:
		return yardstick{expected: c.ExpectedAnswer}
	case ScoringFormat:
		if len(c.Checks) > 0 {
			return yardstick{checks: c.Checks}
		}
		if builtinFormatPrompt(c.TaskID, c.Prompt) {
			return yardstick{rule: builtinFormatValidators[c.TaskID]}
		}
	}
	return yardstick{}
}

func (y yardstick) empty() bool {
	return len(y.criteria) == 0 && len(y.checks) == 0 && y.expected == "" && y.rule == nil
}

// hasYardstick expects every field with its value after the save.
func hasYardstick(c BenchmarkTaskConfig) bool { return !yardstickOf(c).empty() }

// PresentRunnerScores tells whether the runner of version 1, which reads neither expectation nor checks,
// can score a task by the operator's yardstick alone (build note C3).
func PresentRunnerScores(c BenchmarkTaskConfig) bool {
	switch ScoringMethod(c.ScoringMethod) {
	case ScoringLLMJudge:
		return len(usableCriteria(c.JudgeCriteria)) > 0
	case ScoringDeterministic:
		return c.ExpectedAnswer != ""
	case ScoringFormat:
		return len(c.Checks) == 0 && builtinFormatPrompt(c.TaskID, c.Prompt)
	}
	return false
}
