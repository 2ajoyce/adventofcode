package main

import (
	"iter"
	"testing"
)

// lines turns raw test lines into the same parsed iterator ReadInput produces.
func lines(raw []string) iter.Seq[string] {
	return func(yield func(string) bool) {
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

func runCases(t *testing.T, solve func(iter.Seq[string]) (string, error), cases []testCase) {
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
			"obbvb",
		}, output: "16"},
		{name: "AOC Example 2", input: []string{
			"roygbv",
		}, output: "11"},
		{name: "AOC Example 3", input: []string{
			"vbgyor",
		}, output: "30"},
		{name: "AOC Example 4", input: []string{
			"vvvvvv",
		}, output: "35"},
	})
}

func TestSolve2(t *testing.T) {
	runCases(t, Solve2, []testCase{
		{name: "AOC Example 1", input: []string{
			"rybryb",
		}, output: "32"},
		{name: "AOC Example 2", input: []string{
			"vrvbvg",
		}, output: "33"},
		{name: "AOC Example 3", input: []string{
			"groovyyoyo",
		}, output: "55"},
		{name: "AOC Example 4", input: []string{
			"roygbvroygbvroygbv",
		}, output: "103"},
	})
}
