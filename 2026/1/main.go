package main

import (
	"bufio"
	"fmt"
	"iter"
	"os"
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
func ReadInput(path string) iter.Seq[int] {
	return func(yield func(int) bool) {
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
func ParseInput(input string) int {
	return StrToInt(input)
}

func Solve1(input iter.Seq[int]) (string, error) {
	counts := make(map[int]int)
	for line := range input {
		counts[line]++
	}
	largest := 0
	for i, count := range counts {
		if count > counts[largest] || largest == 0 {
			largest = i
		}
	}

	secondLargest := 0
	for i, count := range counts {
		if i == largest {
			continue
		}
		if count > counts[secondLargest] || secondLargest == 0 {
			secondLargest = i
		}
	}

	thirdLargest := 0
	for i, count := range counts {
		if i == largest || i == secondLargest {
			continue
		}
		if count > counts[thirdLargest] || thirdLargest == 0 {
			thirdLargest = i
		}
	}
	return fmt.Sprintf("%d", largest*secondLargest*thirdLargest), nil
}

func Solve2(input iter.Seq[int]) (string, error) {
	counts := make(map[int]int)
	for line := range input {
		counts[line]++
	}
	smallest := 0
	for i, count := range counts {
		if count < counts[smallest] || smallest == 0 {
			smallest = i
		}
	}

	secondSmallest := 0
	for i, count := range counts {
		if i == smallest {
			continue
		}
		if count < counts[secondSmallest] || secondSmallest == 0 {
			secondSmallest = i
		}
	}

	thirdSmallest := 0
	for i, count := range counts {
		if i == smallest || i == secondSmallest {
			continue
		}
		if count < counts[thirdSmallest] || thirdSmallest == 0 {
			thirdSmallest = i
		}
	}
	return fmt.Sprintf("%d", smallest*secondSmallest*thirdSmallest), nil
}
