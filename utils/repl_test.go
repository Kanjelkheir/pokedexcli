package repl

import (
	"strings"
	"testing"
)

func CleanInput(text string) []string {
	fields := strings.Fields(text)
	var final []string
	for _, field := range fields {
		final = append(final, strings.ToLower(field))
	}
	return final
}

var cases = []struct {
	input    string
	expected []string
}{
	{
		input:    "  hello   world",
		expected: []string{"hello", "world"},
	},
	{
		input:    "Run mountains",
		expected: []string{"run", "mountains"},
	},
	{
		input:    "  ", // Test case for all spaces
		expected: []string{},
	},
	{
		input:    "ONE", // Test case for all caps
		expected: []string{"one"},
	},
	{
		input:    "a single word", // Test case for single word
		expected: []string{"a", "single", "word"},
	},
}

func TestCleanInput(t *testing.T) {
	for _, c := range cases {
		actual := CleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("CleanInput(%q) returned %v (length %d), expected %v (length %d)", c.input, actual, len(actual), c.expected, len(c.expected))
			continue
		}

		for i, _ := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("CleanInput(%q) returned %v, expected %v", c.input, actual, c.expected)
				break
			}
		}
	}
}
