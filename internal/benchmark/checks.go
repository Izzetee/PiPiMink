package benchmark

import (
	"encoding/json"
	"errors"
	"regexp"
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

// UnmarshalJSON accepts a string, and a number for the counts.
func (v *CheckValue) UnmarshalJSON(data []byte) error {
	var n json.Number
	if len(data) > 0 && data[0] != '"' {
		if err := json.Unmarshal(data, &n); err != nil {
			return err
		}
		*v = CheckValue(n)
		return nil
	}
	return json.Unmarshal(data, (*string)(v))
}

const (
	maxChecks       = 10
	maxCheckValue   = 1000
	maxCheckPattern = 500
	maxCheckCount   = 100000
	maxWeight       = 10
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
		case "contains", "not_contains", "equals":
			if value == "" {
				return ErrInvalidCheck
			}
		case "max_words", "min_words", "max_lines":
			// ParseUint takes digits only: no sign, fraction or exponent.
			if n, err := strconv.ParseUint(value, 10, 32); err != nil || n > maxCheckCount {
				return ErrInvalidCheck
			}
		case "valid_json":
		case "matches":
			if value == "" || length > maxCheckPattern {
				return ErrInvalidCheck
			}
			if _, err := regexp.Compile(value); err != nil {
				return ErrInvalidCheck
			}
		default:
			return ErrInvalidCheck
		}
	}
	return nil
}
