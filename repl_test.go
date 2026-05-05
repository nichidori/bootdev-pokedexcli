package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "singleword",
			expected: []string{"singleword"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "Charmander   Bulbasaur   Pikachu",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "word1 word2 word3",
			expected: []string{"word1", "word2", "word3"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("input: %q, expected length %d, got %d", c.input, len(c.expected), len(actual))
			continue
		}

		for i := range actual {
			if i >= len(c.expected) || actual[i] != c.expected[i] {
				t.Errorf("input: %q, expected %q, got %q", c.input, c.expected, actual)
				break
			}
		}
	}
}
