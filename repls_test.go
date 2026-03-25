package main

import (
	"fmt"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "    hello world  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)
		for i, _ := range actual {
			expectedWord := c.expected[i]
			fmt.Println(expectedWord)
			// if !reflect.deepEquals(w, expectedWord) {
			// 	t.Fatalf("expected: %v, got: %v", expectedWord, w)
			// }
		}
	}
}
