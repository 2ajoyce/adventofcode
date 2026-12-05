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

type solveTestCase struct {
	name   string
	input  []string
	output string
}

func runSolveCases(t *testing.T, solve func(iter.Seq[string]) (string, error), cases []solveTestCase) {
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
	runSolveCases(t, Solve1, []solveTestCase{
		{name: "AOC Example 1", input: []string{
			"rgbrgbrgbr",
			"?rv",
			"o??v???y",
			"??bg?v??",
			"??b?????",
			"???",
		}, output: "16"},
	})
}

func TestSolve2(t *testing.T) {
	runSolveCases(t, Solve2, []solveTestCase{
		{name: "AOC Example 1", input: []string{
			"rro??",
			"?g",
			"?g???",
			"??r?????",
			"??g?",
			"??",
			"yy?v?o",
			"???v",
			"b?g??",
			"?y??v?or",
			"????r?o",
			"??",
			"?????",
			"?r??v?r",
		}, output: "16"},
	})
}

type sequenceTestCase struct {
	name   string
	input  string
	output string
}

func TestFindSequence(t *testing.T) {
	cases := []sequenceTestCase{
		{name: "AOC Example 1", input: "rgbrgbrgbr", output: "rgb"},
		{name: "AOC Example 2", input: "?rv", output: "vr"},
		{name: "AOC Example 3", input: "o??v???y", output: "o?yv?"},
		{name: "AOC Example 4", input: "??bg?v??", output: "?vbg"},
		{name: "AOC Example 5", input: "??b?????", output: "b"},
		{name: "AOC Example 6", input: "???", output: "?"},
		{name: "Reddit Example 1", input: "r?b", output: "r?b"}, // instruction that can't decompose
		{name: "AOC Example 7", input: "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r", output: "rrovbrgog?yy?vro"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := SmallestSequence(tc.input)
			if result != tc.output {
				t.Errorf("Expected %s with len=%d, got %s with len=%d", tc.output, len(tc.output), result, len(result))
			}
		})
	}
}
