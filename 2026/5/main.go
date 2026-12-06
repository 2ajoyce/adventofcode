package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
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

func ReadInput(path string) []Button {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	r := bufio.NewReader(f)
	line, _ := r.ReadString('\n')
	line = strings.TrimSpace(line)
	return ParseInput(line)
}

type Button interface {
	Push(display int) int
}

var (
	digitBttn          = regexp.MustCompile(`^\[(\d)\]$`)
	multiplyBttn       = regexp.MustCompile(`^\[\*(\d)\]$`)
	divisionBttn       = regexp.MustCompile(`^\[/(\d)\]$`)
	findAndReplaceBttn = regexp.MustCompile(`^\[(\d)->(\d)\]$`)
	octBttn            = regexp.MustCompile(`^\[oct\]$`)
	bkspBttn           = regexp.MustCompile(`^\[bksp\]$`)
)

type DigitButton struct{ d string }

func (b DigitButton) Push(display int) int {
	r := StrToInt(strconv.Itoa(display) + b.d)
	return r
}

type MultiplyButton struct{ n int }

func (b MultiplyButton) Push(display int) int {
	r := display * b.n
	return r
}

// DivisionButton rounds toward zero intentionally
type DivisionButton struct{ n int }

func (b DivisionButton) Push(display int) int {
	r := display / b.n // This breaks on negative numbers, but I don't think we have any in scope
	return r
}

type FindAndReplaceButton struct{ from, to string }

func (b FindAndReplaceButton) Push(display int) int {
	r := StrToInt(strings.ReplaceAll(strconv.Itoa(display), b.from, b.to))
	return r
}

type OctButton struct{}

func (b OctButton) Push(display int) int {
	r := StrToInt(strconv.FormatInt(int64(display), 8))
	return r
}

type BkspButton struct{}

func (b BkspButton) Push(display int) int {
	s := strconv.Itoa(display)
	if len(s) < 2 {
		// Backspacing the only digit leaves 0.
		return 0
	}
	r := StrToInt(s[:len(s)-1])
	return r
}

func NewButton(text string) Button {
	if m := digitBttn.FindStringSubmatch(text); m != nil {
		return DigitButton{d: m[1]}
	}
	if m := multiplyBttn.FindStringSubmatch(text); m != nil {
		return MultiplyButton{n: StrToInt(m[1])}
	}
	if m := divisionBttn.FindStringSubmatch(text); m != nil {
		return DivisionButton{n: StrToInt(m[1])}
	}
	if m := findAndReplaceBttn.FindStringSubmatch(text); m != nil {
		return FindAndReplaceButton{from: m[1], to: m[2]}
	}
	if octBttn.MatchString(text) {
		return OctButton{}
	}
	if bkspBttn.MatchString(text) {
		return BkspButton{}
	}
	panic(fmt.Sprintf("invalid button %q", text))
}

// ParseInput parses the input into the necessary data structure.
// On more complex inputs, this allows us to use lines of text as input for tests
func ParseInput(input string) []Button {
	var buttons []Button
	for b := range strings.FieldsSeq(input) {
		buttons = append(buttons, NewButton(b))
	}
	return buttons
}

func Solve1(input []Button) (string, error) {
	var total int
	var values []int

	// Set up the cache as []display[]button
	var cache [][]int
	cache = make([][]int, 1)

	depth := 0
	maxDepth := 3
	cache = PushButtons(cache, 0, input, depth, maxDepth)

	for i, _ := range cache {
		if len(cache[i]) > 0 {
			values = append(values, i)
		}
	}

	for _, v := range values {
		total += v
	}

	return fmt.Sprintf("%d", total), nil
}

func PushButtons(cache [][]int, display int, input []Button, depth int, maxDepth int) [][]int {
	if depth > maxDepth {
		return cache
	}

	if len(cache) < display {
		for _ = range display - len(cache) + 1 {
			cache = append(cache, []int{})
		}
	}

	cache[display] = make([]int, len(input))
	for i, b := range input {
		r := b.Push(display)
		cache[display][i] = r
	}

	for _, v := range cache[display] {
		cache = PushButtons(cache, v, input, depth+1, maxDepth)
	}

	return cache
}

func Solve2(input []Button) (string, error) {
	var total int
	var values []int

	// Set up the cache as []display[]button
	var cacheValues [][]int
	cacheValues = make([][]int, 10_000)

	cacheValues = PushAllTheButtons(cacheValues, 0, input)

	for i, _ := range cacheValues {
		if len(cacheValues[i]) > 0 {
			values = append(values, i)
		}
	}

	for _, v := range values {
		total += v
	}

	return fmt.Sprintf("%d", total), nil
}

func PushAllTheButtons(cache [][]int, display int, input []Button) [][]int {
	if len(strconv.Itoa(display)) > 4 || len(cache[display]) > 0 {
		return cache
	}

	cache[display] = make([]int, len(input))
	for i, b := range input {
		r := b.Push(display)
		cache[display][i] = r
	}

	for _, v := range cache[display] {
		cache = PushAllTheButtons(cache, v, input)
	}

	return cache
}
