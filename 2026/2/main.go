package main

import (
	"bufio"
	"cmp"
	"fmt"
	"iter"
	"os"
	"slices"
)

func main() {
	// Both parts read the same puzzle input. Pass a path to use another file,
	// e.g. `just run 1 test.txt`.
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	// First Problem
	result, err := Solve1(ReadInput(path))
	if err != nil {
		panic(err)
	}
	fmt.Println(result)

	// Second Problem
	result, err = Solve2(ReadInput(path))
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

// ReadInput returns an iterator over the parsed lines of the file at path.
// Range over it like the old channel: `for line := range input { ... }`.
func ReadInput(path string) iter.Seq[string] {
	return func(yield func(string) bool) {
		f, err := os.Open(path)
		if err != nil {
			panic(err)
		}
		defer f.Close()

		scanner := bufio.NewScanner(f)
		// Allow very long lines (some puzzles are one huge line). The default
		// 64KB limit would otherwise end the scan early.
		scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
		for scanner.Scan() {
			if !yield(ParseInput(scanner.Text())) {
				return
			}
		}
		if err := scanner.Err(); err != nil {
			panic(err)
		}
	}
}

// ParseInput parses the input into the necessary data structure.
// On more complex inputs, this allows us to use lines of text as input for tests
func ParseInput(input string) string {
	return input
}

func Solve1(input iter.Seq[string]) (string, error) {
	total := 0
	for line := range input {
		instructions := StrToArrRune(line)
		wpSet := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
		total = walk(wpSet, instructions)
	}
	return fmt.Sprintf("%d", total), nil
}

func walk(wpSet []rune, instructions []rune) int {
	var wpStack []rune
	total := 0
	wpStack = append(wpStack, wpSet...)
	// The first waypoint doesn't count
	wpStack = wpStack[1:]
	// Iterate over the instructions
	for _, instruction := range instructions {
		if len(wpStack) < 6 {
			wpStack = append(wpStack, wpSet...)
		}
		for wpStack[0] != instruction {
			wpStack = wpStack[1:]
			total++
		}
		wpStack = wpStack[1:]
		total++
	}
	return total
}

func Solve2(input iter.Seq[string]) (string, error) {
	var v int
	for line := range input {
		instructions := StrToArrRune(line)
		wpSet := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

		// Re-order the wpSet so that r is at the end
		var sortedWPSet []rune
		sortedWPSet = append(sortedWPSet, wpSet[1:]...)
		sortedWPSet = append(sortedWPSet, wpSet[:1]...)

		// Reverse the set
		slices.Reverse(sortedWPSet)

		// Create the ranking
		var rank = map[rune]int{}
		for i, wp := range sortedWPSet {
			rank[wp] = i
		}

		slices.SortFunc(instructions, func(a, b rune) int {
			return cmp.Compare(rank[a], rank[b])
		})

		v = walk(wpSet, instructions)
	}
	return fmt.Sprintf("%d", v), nil
}
