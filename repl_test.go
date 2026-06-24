package main

import "testing"

func TestCleanInput (t *testing.T) {
    cases := []struct {
        input string
        expected []string
    }{
        {
            input: "  hello world  ",
            expected: []string{"hello", "world"},
        },
        {
            input: "Charmander Bulbasaur PIKACHU",
            expected: []string{"charmander", "bulbasaur", "pikachu"},
        },
        {
            input: "    ",
            expected: []string{},
        },
        {
            input: "single",
            expected: []string{"single"},
        },
    }

    for _, c := range cases {
        actual := cleanInput(c.input)
        if len(actual) != len(c.expected) {
            t.Errorf("cleanInput(%q): expected length %d, got %d (%v)",
                c.input, len(c.expected), len(actual), actual)
                continue
            }
            
            for i := range actual {
                word := actual[i]
                expectedWord := c.expected[i]
                if word != expectedWord {
                    t.Errorf("cleanInput(%q): index %d = %q, expected %q", 
                        c.input, i, word, expectedWord)
                    }
                }
            }
        }
