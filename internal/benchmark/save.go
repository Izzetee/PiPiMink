package benchmark

import (
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of a save, in characters (design D3 of benchmark-v2).
const (
	maxPrompt               = 32000
	maxExpectation          = 8000
	maxExample              = 16000
	maxCriteria             = 20
	maxCriterionName        = 100
	maxCriterionDescription = 2000
	maxTaskID               = 200
)

// The error texts are the codes the API answers with.
var (
	ErrTaskTooLarge       = errors.New("task_too_large")
	ErrDuplicateCriterion = errors.New("duplicate_criterion")
	ErrInvalidWeight      = errors.New("invalid_weight")
	ErrNoYardstick        = errors.New("no_yardstick")
	ErrInvalidText        = errors.New("invalid_text")
	ErrInvalidTaskID      = errors.New("invalid_task_id")
)

// ValidateText rejects the NUL character, which the store cannot hold, in every text of a task. It
// runs before the store is asked for the task.
func ValidateText(c BenchmarkTaskConfig) error {
	texts := []string{c.TaskID, c.Category, c.Prompt, c.ScoringMethod, c.ExpectedAnswer}
	for _, p := range []*string{c.Expectation, c.GoodExample, c.BadExample} {
		if p != nil {
			texts = append(texts, *p)
		}
	}
	for _, j := range c.JudgeCriteria {
		texts = append(texts, j.Name, j.Description)
	}
	for _, k := range c.Checks {
		texts = append(texts, k.Kind, string(k.Value))
	}
	if slices.ContainsFunc(texts, func(s string) bool { return strings.ContainsRune(s, 0) }) {
		return ErrInvalidText
	}
	return nil
}

// PrepareSave checks a save against the stored task of the same id (nil for a new one) and returns
// what to store. Only a task that is switched on needs a yardstick. A criterion without weight gets the stored one of that
// name, a blank one that of the stored blank one in the same place among the blank ones. The other new fields
// stay nil when not given, which the store keeps. The error never holds task text.
func PrepareSave(in BenchmarkTaskConfig, stored *BenchmarkTaskConfig) (BenchmarkTaskConfig, error) {
	var old BenchmarkTaskConfig
	if stored != nil {
		old = *stored
	}
	// A stored id stays usable, whatever it looks like.
	if stored == nil && (in.TaskID == "." || in.TaskID == ".." || utf8.RuneCountInString(in.TaskID) > maxTaskID || strings.ContainsFunc(in.TaskID, func(r rune) bool { return !unicode.IsPrint(r) })) {
		return in, ErrInvalidTaskID
	}
	if tooLarge(in, old, stored != nil) {
		return in, ErrTaskTooLarge
	}

	in.JudgeCriteria = slices.Clone(in.JudgeCriteria)
	seen := make(map[string]bool, len(in.JudgeCriteria))
	var blanks []JudgeCriterion
	for _, o := range old.JudgeCriteria {
		if o.empty() {
			blanks = append(blanks, o)
		}
	}
	blank := 0
	for i, c := range in.JudgeCriteria {
		var previous *JudgeCriterion
		if c.empty() {
			if blank < len(blanks) {
				previous = &blanks[blank]
			}
			blank++
		} else if j := slices.IndexFunc(old.JudgeCriteria, func(o JudgeCriterion) bool { return !o.empty() && o.Name == c.Name }); j >= 0 {
			previous = &old.JudgeCriteria[j]
		}
		if !c.empty() {
			if seen[c.Name] {
				return in, ErrDuplicateCriterion
			}
			seen[c.Name] = true
		}
		if c.Weight == nil && previous != nil {
			in.JudgeCriteria[i].Weight = previous.Weight
		}
		if !validWeight(in.JudgeCriteria[i].Weight) {
			return in, ErrInvalidWeight
		}
	}
	// Stored checks were valid when saved.
	if err := ValidateChecks(in.Checks); err != nil {
		return in, err
	}

	result := in
	if result.Expectation == nil {
		result.Expectation = old.Expectation
	}
	if result.Checks == nil {
		result.Checks = old.Checks
	}
	if result.Enabled && !hasYardstick(result) {
		return in, ErrNoYardstick
	}
	return in, nil
}

// tooLarge lets a save repeat a stored value above its limit, but not write another one.
func tooLarge(in, old BenchmarkTaskConfig, exists bool) bool {
	over := func(value, stored string, limit int) bool {
		return utf8.RuneCountInString(value) > limit && (!exists || value != stored)
	}
	overPtr := func(value, stored *string, limit int) bool {
		return value != nil && utf8.RuneCountInString(*value) > limit && (stored == nil || *value != *stored)
	}
	if over(in.Prompt, old.Prompt, maxPrompt) ||
		over(in.ExpectedAnswer, old.ExpectedAnswer, maxExpectation) ||
		overPtr(in.Expectation, old.Expectation, maxExpectation) ||
		overPtr(in.GoodExample, old.GoodExample, maxExample) ||
		overPtr(in.BadExample, old.BadExample, maxExample) {
		return true
	}

	sameText := func(a, b JudgeCriterion) bool { return a.Name == b.Name && a.Description == b.Description }
	if len(in.JudgeCriteria) > maxCriteria && !slices.EqualFunc(in.JudgeCriteria, old.JudgeCriteria, sameText) {
		return true
	}
	for _, c := range in.JudgeCriteria {
		if utf8.RuneCountInString(c.Name) > maxCriterionName &&
			!slices.ContainsFunc(old.JudgeCriteria, func(o JudgeCriterion) bool { return o.Name == c.Name }) {
			return true
		}
		if utf8.RuneCountInString(c.Description) > maxCriterionDescription &&
			!slices.ContainsFunc(old.JudgeCriteria, func(o JudgeCriterion) bool { return o.Name == c.Name && o.Description == c.Description }) {
			return true
		}
	}
	return false
}
