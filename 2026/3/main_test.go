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
		{name: "AOC Example OneSquare 1", input: []string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, output: "1"},
		{name: "AOC Example OneSquare 2", input: []string{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		}, output: "1"},
		{name: "AOC Example OneSquare 3", input: []string{
			".....",
			".....",
			".##..",
			".##..",
			".....",
		}, output: "1"},
		{name: "AOC Example OneSquare 4", input: []string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, output: "1"},
		{name: "AOC Example TwoSquare 1", input: []string{
			"#..#",
			".##.",
			".##.",
			"#..#",
		}, output: "2"},
		{name: "AOC Example TwoSquare 2", input: []string{
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		}, output: "2"},
		{name: "AOC Example TwoSquare 3", input: []string{
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		}, output: "2"},
		{name: "AOC Example TwoSquare 4", input: []string{
			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		}, output: "2"},
		{name: "AOC Example FiveSquare", input: []string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		}, output: "5"},
		{name: "AOC Example ThirtySquare", input: []string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		}, output: "30"},
	})
}

func TestSolve2(t *testing.T) {
	runCases(t, Solve2, []testCase{
		{name: "AOC Example OneSquare 1", input: []string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, output: "1"},
		{name: "AOC Example OneSquare 2", input: []string{
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		}, output: "1"},
		{name: "AOC Example OneSquare 3", input: []string{
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		}, output: "1"},
		{name: "AOC Example OneSquare 4", input: []string{
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		}, output: "1"},
		{name: "AOC Example SixSquare 1", input: []string{
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		}, output: "6"},
		{name: "AOC Example SixSquare 2", input: []string{
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		}, output: "6"},

		{name: "AOC Example FiveSquare 1", input: []string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, output: "5"},
		{name: "AOC Example BigSquare", input: []string{
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		}, output: "196"},
	})
}
