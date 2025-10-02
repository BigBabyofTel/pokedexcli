package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{input: "Hello world",
			expected: []string{"hello", "world"}},
		{
			input:    "	picKACHU BulBASAUR",
			expected: []string{"pickachu", "bulbasaur"},
		},
		{
			input:    "  This is A TEST  ",
			expected: []string{"this", "is", "a", "test"},
		},
	}

	for i, c := range cases {
		actual := cleanInput(c.input)
		expected := c.expected
		if len(actual) != len(expected) {
			t.Errorf("test case %d: length of two slices are not the same, got: %q, want %q, input: %q", i, actual, expected, c.input)
		}
		for j := range actual {
			word := actual[j]
			expectedWord := expected[j]
			if word != expectedWord {
				t.Errorf("test case %d: word mismatch at index %d: got %q, want %q. Input: %q", i, j, word, expectedWord, c.input)
			}

		}
	}
}
