package main

import (
	"bufio"
	"fmt"
	"iter"
	"math"
	"os"
	"strings"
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
		s := SmallestSequence(line)
		total += len(s)
	}
	return fmt.Sprintf("%d", total), nil
}

func chunk(s string, n int) []string {
	var out []string
	for i := 0; i < len(s); i += n {
		end := min(i+n, len(s))
		out = append(out, s[i:end])
	}
	return out
}

func SmallestSequence(instructions string) string {
	var seq strings.Builder

	for seqLen := 1; seqLen < len(instructions); seqLen++ {
		chunks := chunk(instructions, seqLen)
		// Reconcile the chunks into a sequence if possible
		for i := range seqLen {
			letter := ""
			failed := false
			for _, c := range chunks {

				if i >= len(c) || c[i] == '?' {
					continue
				}
				if letter == "" {
					letter = string(c[i])
				} else if letter != string(c[i]) {
					failed = true
					break
				}
			}
			if failed {
				seq.Reset()
				break
			}
			if letter == "" {
				letter = "?"
			}
			seq.WriteString(letter)

		}

		if len(seq.String()) < 1 {
			continue
		}

		count := int(math.Ceil(float64(len(instructions)) / float64(len(seq.String()))))
		repeatedSeq := strings.Repeat(seq.String(), count)
		trimmedRepeatedSeq := repeatedSeq[:len(instructions)]
		failed := false
		for i := range instructions {
			if instructions[i] == '?' || instructions[i] == trimmedRepeatedSeq[i] {
				continue
			} else {
				failed = true
			}
		}
		if failed {
			continue
		}
		return seq.String()
	}
	return instructions
}

func Solve2(input iter.Seq[string]) (string, error) {
	total := 0
	barcode := strings.Builder{}
	for line := range input {
		barcode.WriteString(strings.TrimRight(line, "\r\n"))
	}
	s := SmallestSequence(barcode.String())
	total += len(s)

	return fmt.Sprintf("%d", total), nil
}
