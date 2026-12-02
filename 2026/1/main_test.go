package main

import (
	"iter"
	"testing"
)

// lines turns raw test lines into the same parsed iterator ReadInput produces.
func lines(raw []string) iter.Seq[int] {
	return func(yield func(int) bool) {
		for _, l := range raw {
			if !yield(ParseInput(l)) {
				return
			}
		}
	}
}

type testCase struct {
	name   string
	input  []string
	output string
}

func runCases(t *testing.T, solve func(iter.Seq[int]) (string, error), cases []testCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := solve(lines(tc.input))
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if result != tc.output {
				t.Errorf("Expected %s, got %s", tc.output, result)
			}
		})
	}
}

func TestSolve1(t *testing.T) {
	runCases(t, Solve1, []testCase{
		{name: "AOC Example 1", input: []string{
			"57",
			"57",
			"55",
			"57",
			"76",
			"78",
			"57",
			"45",
			"43",
			"78",
			"43",
			"76",
			"43",
			"78",
			"57",
			"45",
			"57",
			"76",
			"43",
			"43",
			"76",
		}, output: "186276"},
	})
}

func TestSolve2(t *testing.T) {
	runCases(t, Solve2, []testCase{
		{name: "AOC Example 1", input: []string{
			"57",
			"57",
			"55",
			"57",
			"76",
			"78",
			"57",
			"45",
			"43",
			"78",
			"43",
			"76",
			"43",
			"78",
			"57",
			"45",
			"57",
			"76",
			"43",
			"43",
			"76",
		}, output: "193050"},
	})
}
