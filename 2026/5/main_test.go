package main

import "testing"

// Single-line template: each case is one raw input string, parsed with
// ParseInput and handed straight to the solver. No iterators.

type testCase struct {
	name   string
	input  string
	output string
}

func runCases[T any](t *testing.T, solve func(T) (string, error), parse func(string) T, cases []testCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := solve(parse(tc.input))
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
	runCases(t, Solve1, ParseInput, []testCase{
		{name: "AOC Example 1", input: "[9] [*9] [/2] [1->9] [oct] [bksp]", output: "4268"},
	})
}

func TestSolve2(t *testing.T) {
	t.Skip("Part 2 example not added yet")
	runCases(t, Solve2, ParseInput, []testCase{
		{name: "AOC Example 1", input: "123456", output: "6"},
	})
}
