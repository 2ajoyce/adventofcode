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

type coord struct {
	x int
	y int
}

func Solve1(input iter.Seq[string]) (string, error) {
	total := 0
	board := make([]string, 0)
	for line := range input {
		board = append(board, line)
	}
	rows, cols := toRowsAndColumns(board)

	for _, row := range rows {
		for topLeftCornerIdx, topLeftCorner := range row { // Validated this idx
			topRightCorners := getTopRightCorners(row, topLeftCornerIdx)
			for _, topRightCorner := range topRightCorners {
				bottomRightCorners := getBottomRightCorners(cols[topRightCorner.y], topRightCorner)
				for _, bottomRightCorner := range bottomRightCorners {
					bottomLeftCorners := getBottomLeftCorners(rows[bottomRightCorner.x], bottomRightCorner)
					for _, bottomLeftCorner := range bottomLeftCorners {
						if bottomLeftCorner.y == topLeftCorner.y {
							// Only count it if it is square
							// I didn't realize we were only counting squares till I was already done
							if isSquare(topLeftCorner, topRightCorner, bottomRightCorner, bottomLeftCorner) {
								total++
							}
						}
					}
				}
			}
		}
	}

	return fmt.Sprintf("%d", total), nil
}

// Returns the data parsed into rows, and parsed into columns
// The data is stored as a map of slices as
// I expect to use it as
// - rows[rowNumber]=columns in this row containing a corner
// - columns[columnNumber]=rows in this column containing a corner
func toRowsAndColumns(board []string) (map[int][]coord, map[int][]coord) {
	rows := make(map[int][]coord)
	cols := make(map[int][]coord)

	for r, line := range board {
		rows[r] = make([]coord, 0)
		for c, char := range line {
			if cols[c] == nil {
				cols[c] = make([]coord, 0)
			}
			if char == '.' {
				continue
			} else if char == '#' {
				corner := coord{r, c}
				rows[r] = append(rows[r], corner)
				cols[c] = append(cols[c], corner)
			} else {
				fmt.Printf("Unexpected char [%c] at row %d, col %d\n", char, r, c)
			}
		}
	}

	return rows, cols
}

// Gets any corners in the row to the right of the first corner
func getTopRightCorners(row []coord, topLeftCornerIdx int) []coord {
	if len(row) <= topLeftCornerIdx {
		return nil
	}
	return row[topLeftCornerIdx+1:]
}

// Gets any corners in the column below the top right corner
func getBottomRightCorners(col []coord, topRightCorner coord) []coord {
	corners := make([]coord, 0)
	for _, r := range col {
		if r.x > topRightCorner.x {
			corners = append(corners, r)
		}
	}
	return corners
}

// Gets any corners in the row left of the corner
func getBottomLeftCorners(row []coord, bottomRightCorner coord) []coord {
	corners := make([]coord, 0)
	for _, c := range row {
		if c.y < bottomRightCorner.y {
			corners = append(corners, c)
		}
	}
	return corners
}

func isSquare(tL coord, tR coord, bR coord, bL coord) bool {
	topLength := tR.y - tL.y
	bottomLength := bR.y - bL.y
	leftLength := bL.x - tL.x
	rightLength := bR.x - tR.x
	if topLength == bottomLength && topLength == leftLength && topLength == rightLength {
		return true
	}
	return false
}

// Everything above here is from the first half, where I built it trying to find all rectangles because I mis-read
// the problem

func (c coord) Compare(o coord) int {
	return cmp.Or(cmp.Compare(c.x, o.x), cmp.Compare(c.y, o.y))
}

type square struct {
	corners [4]coord
}

func newSquare(a, b, c, d coord) square {
	s := square{corners: [4]coord{a, b, c, d}}
	slices.SortFunc(s.corners[:], coord.Compare)
	return s
}

func isRightAngle(a, b, c coord) bool {
	return (a.x-b.x)*(c.x-b.x)+(a.y-b.y)*(c.y-b.y) == 0
}

func Solve2(input iter.Seq[string]) (string, error) {
	corners := make([]coord, 0)
	y := 0
	for line := range input {
		for x, char := range line {
			if char == '.' {
				continue
			} else if char == '#' {
				corners = append(corners, coord{x, y})
			}
		}
		y++
	}

	squares := make([]square, 0)

	// For every corner
	for _, topLeftCorner := range corners {
		for _, topRightCorner := range corners {
			if topRightCorner.x <= topLeftCorner.x {
				continue
			}
			sideLength := topRightCorner.x - topLeftCorner.x
			for _, bottomRightCorner := range corners {
				if bottomRightCorner.y != topRightCorner.y+sideLength {
					continue
				}
				for _, bottomLeftCorner := range corners {
					if bottomLeftCorner.x != bottomRightCorner.x-sideLength {
						continue
					}
					if bottomLeftCorner.y-sideLength != topLeftCorner.y {
						continue
					}
					s := newSquare(topLeftCorner, topRightCorner, bottomRightCorner, bottomLeftCorner)
					if isRightAngle(topLeftCorner, topRightCorner, bottomRightCorner) && !slices.Contains(squares, s) {
						squares = append(squares, s)
					}
				}
			}
		}
	}

	return fmt.Sprintf("%d", len(squares)), nil
}
