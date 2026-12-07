package main

import (
	"iter"
	"testing"
)

// lines turns raw test lines into the same parsed iterator ReadInput produces.
func lines(raw []string) iter.Seq[Light] {
	return func(yield func(light Light) bool) {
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

func runCases(t *testing.T, solve func(iter.Seq[Light]) (string, error), cases []testCase) {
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
			"7-8",
			"6-9,8",
			"1-4,6",
			"5-7,6,2",
			"9-2,4",
			"3-1",
			"8-3",
		}, output: "6"},
	})
}

func TestSolve2(t *testing.T) {
	t.Skip("Part 2 example not added yet")
	runCases(t, Solve2, []testCase{
		{name: "AOC Example 1", input: []string{
			"123",
			"456",
		}, output: "6"},
	})
}
