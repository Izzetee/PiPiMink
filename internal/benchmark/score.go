package benchmark

import (
	"errors"
	"slices"
)

// ErrInvalidPoints reports points that are not one number from 0 to 10 per criterion.
var ErrInvalidPoints = errors.New("invalid_points")

const maxPoints = 10

// Scoring scores the answers to one task by its yardstick. Make it once per task with NewScoring.
type Scoring struct {
	criteria []JudgeCriterion
	weights  []float64 // of the criteria
	checks   []compiledCheck
	expected string
	rule     func(string) float64
}

// NewScoring takes what the task is scored by, and does not change the task. It fails with
// ErrNoYardstick when the operator wrote nothing to score by, and with ErrInvalidCheck or
// ErrInvalidWeight when what he stored cannot be evaluated.
func NewScoring(c BenchmarkTaskConfig) (*Scoring, error) {
	y := yardstickOf(c)
	if y.empty() {
		return nil, ErrNoYardstick
	}
	s := &Scoring{expected: y.expected, rule: y.rule}
	for _, j := range y.criteria {
		if !validWeight(j.Weight) {
			return nil, ErrInvalidWeight
		}
		s.weights = append(s.weights, weightOf(j.Weight))
		if j.Weight != nil {
			w := *j.Weight
			j.Weight = &w
		}
		s.criteria = append(s.criteria, j)
	}
	checks, err := compileChecks(y.checks)
	if err != nil {
		return nil, err
	}
	s.checks = checks
	return s, nil
}

// Criteria returns what a judge rates, in the order Score takes the points. With none, no judge is
// called.
func (s *Scoring) Criteria() []JudgeCriterion { return slices.Clone(s.criteria) }

// CheckResults tells for each check of the yardstick whether the answer passes it.
func (s *Scoring) CheckResults(answer string) []bool {
	var results []bool
	for _, c := range s.checks {
		results = append(results, c.passes(answer))
	}
	return results
}

// Score is the answer score in 0 to 1 (design D3), with points of 0 to 10 for each of Criteria. A
// fixed-answer task and a built-in format task are scored by their answer or rule alone. With an
// error there is no score.
func (s *Scoring) Score(answer string, points []float64) (float64, error) {
	if len(s.criteria) == 0 && len(s.checks) == 0 && s.expected == "" && s.rule == nil {
		return 0, ErrNoYardstick
	}
	if len(points) != len(s.criteria) {
		return 0, ErrInvalidPoints
	}
	for _, p := range points {
		// Written so that NaN fails too.
		if !(p >= 0 && p <= maxPoints) {
			return 0, ErrInvalidPoints
		}
	}
	switch {
	case s.rule != nil:
		return s.rule(answer), nil
	case s.expected != "":
		return containsExpected(s.expected, answer), nil
	}

	weights := slices.Clone(s.weights)
	values := make([]float64, 0, len(points)+len(s.checks))
	for _, p := range points {
		values = append(values, p/maxPoints)
	}
	for _, c := range s.checks {
		weights = append(weights, c.weight)
		value := 0.0
		if c.passes(answer) {
			value = 1
		}
		values = append(values, value)
	}
	// Any weight above 0 is allowed. Divided by the largest one, tiny weights neither vanish from the
	// sum nor lose their ratio.
	largest := slices.Max(weights)
	sum, total := 0.0, 0.0
	for i, w := range weights {
		sum += w / largest * values[i]
		total += w / largest
	}
	return sum / total, nil
}
