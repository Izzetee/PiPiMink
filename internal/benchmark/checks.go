package benchmark

import (
	"encoding/json"
	"errors"
	"regexp/syntax"
	"strconv"
	"unicode/utf8"
)

// Check is a condition on an answer that code decides (design D3 of benchmark-v2).
type Check struct {
	Kind   string     `json:"kind"`
	Value  CheckValue `json:"value"`
	Weight *float64   `json:"weight,omitempty"` // above 0 to 10; nil = 1
}

// CheckValue is the text or count a check compares with.
type CheckValue string

// UnmarshalJSON requires a value of the type of the kind: a count is a whole number, also written as
// a string; every other kind takes a string. valid_json has none: a missing or null one is read as
// the empty string, which is how it is stored. ValidateChecks judges the content.
func (c *Check) UnmarshalJSON(data []byte) error {
	var in struct {
		Kind   string          `json:"kind"`
		Value  json.RawMessage `json:"value"`
		Weight *float64        `json:"weight"`
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return ErrInvalidCheck
	}
	if len(in.Value) == 0 || string(in.Value) == "null" {
		if in.Kind != "valid_json" {
			return ErrInvalidCheck
		}
		in.Value = json.RawMessage(`""`)
	}
	var value string
	if isCount(in.Kind) && in.Value[0] != '"' {
		var n json.Number
		if err := json.Unmarshal(in.Value, &n); err != nil {
			return ErrInvalidCheck
		}
		value = string(n)
	} else if err := json.Unmarshal(in.Value, &value); err != nil {
		return ErrInvalidCheck
	}
	*c = Check{Kind: in.Kind, Value: CheckValue(value), Weight: in.Weight}
	return nil
}

func isCount(kind string) bool {
	return kind == "max_words" || kind == "min_words" || kind == "max_lines"
}

const (
	maxChecks       = 10
	maxCheckValue   = 1000
	maxCheckPattern = 500
	maxCheckCount   = 100000
	// maxPatternProgram bounds the compiled size of a pattern, which with the length of the answer
	// decides the matching time (build note C7 of benchmark-v2).
	maxPatternProgram = 150
	maxWeight         = 10
)

// ErrInvalidCheck reports a check outside the kinds and bounds of design D3.
var ErrInvalidCheck = errors.New("invalid_check")

func validWeight(w *float64) bool { return w == nil || (*w > 0 && *w <= maxWeight) }

// ValidateChecks tells whether every check can be evaluated as written.
func ValidateChecks(checks []Check) error {
	if len(checks) > maxChecks {
		return ErrInvalidCheck
	}
	for _, c := range checks {
		value := string(c.Value)
		length := utf8.RuneCountInString(value)
		if !validWeight(c.Weight) || length > maxCheckValue {
			return ErrInvalidCheck
		}
		switch c.Kind {
		case "equals":
		case "valid_json":
			// A value would have no effect, which the operator would not notice.
			if value != "" {
				return ErrInvalidCheck
			}
		case "contains", "not_contains":
			if value == "" {
				return ErrInvalidCheck
			}
		case "max_words", "min_words", "max_lines":
			// ParseUint takes digits only: no sign, fraction or exponent.
			if n, err := strconv.ParseUint(value, 10, 32); err != nil || n > maxCheckCount {
				return ErrInvalidCheck
			}
		case "matches":
			if value == "" || length > maxCheckPattern || !boundedPattern(value) {
				return ErrInvalidCheck
			}
		default:
			return ErrInvalidCheck
		}
	}
	return nil
}

// boundedPattern tells whether pattern is RE2, as package regexp takes it, and small enough.
func boundedPattern(pattern string) bool {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return false
	}
	prog, err := syntax.Compile(re.Simplify())
	return err == nil && len(prog.Inst) <= maxPatternProgram
}
