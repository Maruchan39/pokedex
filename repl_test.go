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
			input:    "  bulbasaur  charmander  ",
			expected: []string{"bulbasaur", "charmander"},
		},
		{
			input:    "bulbasaur",
			expected: []string{"bulbasaur"},
		},
		{
			input:    "Bulbasaur ",
			expected: []string{"bulbasaur"},
		},

		{
			input:    "Bulbasaur Charmander PIKACHU meow",
			expected: []string{"bulbasaur", "charmander", "pikachu", "meow"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Expected actual length and expected lenght to be equel")
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Expected actual word to match the expected word")

			}
		}
	}
}
