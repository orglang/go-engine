package uniqsym

import (
	"fmt"
	"strings"
	"unicode"
)

// ValidateLtreeString checks whether value can be stored in a PostgreSQL ltree
// column. Qualified symbols are stored as ltree paths even though the domain
// value itself is intentionally more permissive.
func ValidateLtreeString(value string) error {
	if value == "" {
		return fmt.Errorf("invalid ltree path: empty value")
	}
	for _, label := range strings.Split(value, ".") {
		if label == "" {
			return fmt.Errorf("invalid ltree path %q: empty label", value)
		}
		if len([]rune(label)) > 1000 {
			return fmt.Errorf("invalid ltree path %q: label exceeds 1000 characters", value)
		}
		for _, r := range label {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
				return fmt.Errorf("invalid ltree path %q: unsupported character %q", value, r)
			}
		}
	}
	return nil
}
