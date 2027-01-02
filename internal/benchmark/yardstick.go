package benchmark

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

// hasYardstick expects every field with its value after the save.
func hasYardstick(c BenchmarkTaskConfig) bool {
	switch ScoringMethod(c.ScoringMethod) {
	case ScoringLLMJudge:
		return len(usableCriteria(c.JudgeCriteria)) > 0 || (c.Expectation != nil && *c.Expectation != "") || len(c.Checks) > 0
	case ScoringDeterministic:
		return c.ExpectedAnswer != ""
	case ScoringFormat:
		return len(c.Checks) > 0 || builtinFormatPrompt(c.TaskID, c.Prompt)
	}
	return false
}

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
