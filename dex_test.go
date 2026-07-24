package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{input: "  Hello World   ",
			expected: []string{"hello", "world"},
		},
		{input: "Hello\tWorld",
			expected: []string{"hello", "world"},
		},
		{input: "Hello    World\n",
			expected: []string{"hello", "world"},
		},
		{input: "HEllO    WorLd\n",
			expected: []string{"hello", "world"},
		},
	}

	for i, c := range cases {
		actual := cleanInput(c.input)
		// Check the expected result against the actual
		// If they don't match, note an error
		if len(actual) != len(c.expected) {
			t.Errorf("Case %d failed. Expected length %d, but received length %d", i, len(c.expected), len(actual))
		}
		for j := range actual {
			if actual[j] != c.expected[j] {
				t.Errorf("Case %d failed. Actual output: %s, Expected: %s", i, actual[j], c.expected[j])
			}
		}
	}
}
