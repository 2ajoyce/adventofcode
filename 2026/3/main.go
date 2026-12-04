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
		fmt.Printf("For row %d\n", row)
		for topLeftCornerIdx, topLeftCorner := range row { // Validated this idx
			topRightCorners := getTopRightCorners(row, topLeftCornerIdx)
			fmt.Printf("TopLeftCorner %d -> TopRightCorners %d\n", topLeftCorner, topRightCorners)
			for _, topRightCorner := range topRightCorners {
				bottomRightCorners := getBottomRightCorners(cols[topRightCorner.y], topRightCorner)
				fmt.Printf("TopRightCorner %d -> BottomRightCorners %d\n", topRightCorner, bottomRightCorners)
				for _, bottomRightCorner := range bottomRightCorners {
					bottomLeftCorners := getBottomLeftCorners(rows[bottomRightCorner.x], bottomRightCorner)
					fmt.Printf("BottomRightCorner %d -> BottomLeftCorners %d\n", bottomRightCorner, bottomLeftCorners)
					for _, bottomLeftCorner := range bottomLeftCorners {
						if bottomLeftCorner.y == topLeftCorner.y {
							fmt.Printf("BottomLeftCorner %d -> TopLeftCorners %d\n", bottomLeftCorner, topLeftCorner)
							total++
						}
					}
				}
			}
		}
	}

	return fmt.Sprintf("%d", total), nil
}

func Solve2(input iter.Seq[string]) (string, error) {
	total := 0
	for line := range input {
		total += len(line) // Increment the total by the number of characters in the line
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

	fmt.Println("Rows")
	for _, row := range rows {
		fmt.Printf("%d\n", row)
	}
	fmt.Println("Cols")
	for _, col := range cols {
		fmt.Printf("%d\n", col)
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
