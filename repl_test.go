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
			input:    " hello there dood",
			expected: []string{"hello", "there", "dood"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) == 0 {
			t.Errorf("Empty result")
			t.Fail()
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("cleanInput failed")
				t.Fail()
			}
		}
	}
}
