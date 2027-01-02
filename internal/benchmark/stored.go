package benchmark

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

var errUnknownKey = errors.New("unknown key in a stored criterion or check")

// DecodeStored reads the stored lists of a task into c. Unlike a request, a stored element must not
// hold a key the decoder would drop: the next save would remove it. The error may quote task text.
func DecodeStored(criteria, checks []byte, c *BenchmarkTaskConfig) error {
	if err := json.Unmarshal(criteria, &c.JudgeCriteria); err != nil {
		return err
	}
	if err := json.Unmarshal(checks, &c.Checks); err != nil {
		return err
	}
	if !knownKeys(criteria, "Name", "Description", "Weight") || !knownKeys(checks, "kind", "value", "weight") {
		return errUnknownKey
	}
	return nil
}

// knownKeys matches as encoding/json does, without regard to case, and takes each field once.
func knownKeys(list []byte, fields ...string) bool {
	var items []map[string]json.RawMessage
	if json.Unmarshal(list, &items) != nil {
		return false
	}
	for _, item := range items {
		seen := make(map[int]bool, len(item))
		for key := range item {
			i := slices.IndexFunc(fields, func(f string) bool { return strings.EqualFold(f, key) })
			if i < 0 || seen[i] {
				return false
			}
			seen[i] = true
		}
	}
	return true
}
