package benchmark

import (
	"encoding/json"
	"errors"
	"regexp"
	"regexp/syntax"
	"strconv"
	"strings"
	"unicode"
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

// weightOf reads an absent weight as 1.
func weightOf(w *float64) float64 {
	if w == nil {
		return 1
	}
	return *w
}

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

// compiledCheck is a check made ready once per task. passes sees the answer as the model gave it.
type compiledCheck struct {
	weight float64
	passes func(answer string) bool
}

// compileChecks fails with ErrInvalidCheck when a check cannot be evaluated, by the rules of a save.
func compileChecks(checks []Check) ([]compiledCheck, error) {
	if err := ValidateChecks(checks); err != nil {
		return nil, err
	}
	var compiled []compiledCheck
	for _, c := range checks {
		passes, err := c.compile()
		if err != nil {
			return nil, err
		}
		compiled = append(compiled, compiledCheck{weight: weightOf(c.Weight), passes: passes})
	}
	return compiled, nil
}

// compile expects a check that ValidateChecks accepted.
func (c Check) compile() (func(string) bool, error) {
	value := string(c.Value)
	switch c.Kind {
	case "contains", "not_contains":
		folded, want := foldCase(value), c.Kind == "contains"
		return func(answer string) bool { return strings.Contains(foldCase(answer), folded) == want }, nil
	case "equals":
		trimmed := strings.TrimSpace(value)
		return func(answer string) bool { return strings.TrimSpace(answer) == trimmed }, nil
	case "valid_json":
		return func(answer string) bool { return json.Valid([]byte(strings.TrimSpace(answer))) }, nil
	case "matches":
		re, err := regexp.Compile(value)
		if err != nil {
			return nil, ErrInvalidCheck
		}
		return re.MatchString, nil
	case "max_words", "min_words", "max_lines":
		n, err := strconv.Atoi(value)
		if err != nil {
			return nil, ErrInvalidCheck
		}
		switch c.Kind {
		case "max_words":
			return func(answer string) bool { return len(strings.Fields(answer)) <= n }, nil
		case "min_words":
			return func(answer string) bool { return len(strings.Fields(answer)) >= n }, nil
		}
		return func(answer string) bool { return nonBlankLines(answer) <= n }, nil
	}
	return nil, ErrInvalidCheck
}

// foldCase maps every character to one form of its Unicode simple case folding. Bytes that are no
// UTF-8 stay as they are.
func foldCase(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError && size == 1 {
			b.WriteByte(s[0])
		} else {
			lowest := r
			for other := unicode.SimpleFold(r); other != r; other = unicode.SimpleFold(other) {
				if other < lowest {
					lowest = other
				}
			}
			b.WriteRune(lowest)
		}
		s = s[size:]
	}
	return b.String()
}

// nonBlankLines counts the lines that hold more than white space.
func nonBlankLines(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}
