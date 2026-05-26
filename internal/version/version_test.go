package version

import (
	"strings"
	"testing"
)

func TestStringContainsAllFields(t *testing.T) {
	s := String()
	for _, want := range []string{"version=", "commit=", "built="} {
		if !strings.Contains(s, want) {
			t.Errorf("String() = %q, want substring %q", s, want)
		}
	}
}

func TestDefaultValuesAreNotEmpty(t *testing.T) {
	// Defaults should be "unknown" when not overridden by LDFLAGS.
	// We don't check the exact value (LDFLAGS may have overridden in CI),
	// only that they're non-empty strings.
	for name, value := range map[string]string{
		"Version": Version,
		"Commit":  Commit,
		"Date":    Date,
	} {
		if value == "" {
			t.Errorf("%s is empty", name)
		}
	}
}
