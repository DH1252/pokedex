package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			input:    "  hello    world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello\tworld",
			expected: []string{"hello", "world"},
		},
		{
			input:    "HeLLo WoRLD",
			expected: []string{"hello", "world"},
		},
		{
			input:    "\nhello world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello\nworld",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  hello \n world \t foo ",
			expected: []string{"hello", "world", "foo"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q) == %q, want %q", c.input, actual, c.expected)
			continue
		}
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("cleanInput(%q)[%d] == %q, want %q", c.input, i, actual[i], c.expected[i])
			}
		}
	}
}
