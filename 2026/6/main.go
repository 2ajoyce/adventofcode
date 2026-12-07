package main

import (
	"bufio"
	"fmt"
	"iter"
	"os"
	"slices"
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
	coords := []Coord{
		Coord{47, 30},
		Coord{29, 59},
		Coord{56, 35},
	}
	light := 2026
	result, err = Solve2(ReadInput(path), coords, light)
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

// ReadInput returns an iterator over the parsed lines of the file at path.
// Range over it like the old channel: `for line := range input { ... }`.
func ReadInput(path string) iter.Seq[Light] {
	return func(yield func(light Light) bool) {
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

type Coord struct {
	X, Y int
}

type Light struct {
	Id          int
	Connections []int // the ids of connected lights
}

// ParseInput parses the input into the necessary data structure.
// On more complex inputs, this allows us to use lines of text as input for tests
func ParseInput(input string) Light {
	s := strings.Split(input, "-")
	c := strings.Split(s[1], ",")
	var conn []int
	for _, c := range c {
		i := StrToInt(c)
		conn = append(conn, i)
	}
	if StrToInt(s[0]) == 0 {
		panic(fmt.Errorf("one of the lights has id 0, this breaks downstream logic"))
	}
	return Light{
		Id:          StrToInt(s[0]),
		Connections: conn,
	}
}

func Solve1(input iter.Seq[Light]) (string, error) {
	lights := make(map[int][]int)
	for line := range input {
		lights[line.Id] = line.Connections
	}

	// Duplicate connections to ensure all connections are 2 way
	for id, connections := range lights {
		for _, conn := range connections {
			if !slices.Contains(lights[conn], id) {
				lights[conn] = append(lights[conn], id)
			}
		}
	}

	// Search for corners
	corners := make(map[int][]int)
	for id, connections := range lights {
		if len(connections) == 0 {
			return "", fmt.Errorf("light %d has no connections", id)
		}
		if len(connections) == 2 {
			corners[id] = connections
		}
	}

	var firstCorner int
	for id, _ := range corners {
		firstCorner = id
	}

	queue := make([]int, 0)
	shortestDistance := make(map[int]int)
	priorNode := make(map[int]int)

	queue = append(queue, firstCorner)
	shortestDistance[firstCorner] = 0

	for len(queue) > 0 {
		for _, conn := range lights[queue[0]] {
			if _, ok := shortestDistance[conn]; !ok {
				queue = append(queue, conn)
				shortestDistance[conn] = shortestDistance[queue[0]] + 1
				priorNode[conn] = queue[0]
			}
			// We assume the first visit to a node is the shortest and do not check distance
			// on future visits
		}
		queue = queue[1:]
	}

	var secondCorner int
	firstSideLen := len(lights)
	for id, _ := range corners {
		if id == firstCorner {
			continue
		}
		if shortestDistance[id] < firstSideLen {
			secondCorner = id
			firstSideLen = shortestDistance[id]
		}
	}
	var thirdCorner int
	for id, _ := range corners {
		if id == firstCorner || id == secondCorner {
			continue
		}
		if shortestDistance[id] == firstSideLen {
			thirdCorner = id
		}
	}

	// Walk backwards to the first corner
	firstEdge := []int{secondCorner}
	for firstEdge[len(firstEdge)-1] != firstCorner {
		firstEdge = append(firstEdge, priorNode[firstEdge[len(firstEdge)-1]])
	}

	slices.Reverse(firstEdge)

	// Walk backwards to the third corner
	secondEdge := []int{thirdCorner}
	for secondEdge[len(secondEdge)-1] != firstCorner {
		secondEdge = append(secondEdge, priorNode[secondEdge[len(secondEdge)-1]])
	}

	slices.Reverse(secondEdge)

	// Initialize the grid
	grid := make([][]int, len(firstEdge))
	seen := make(map[int]bool) // So we don't have to search the whole grid each time
	for i := range grid {
		grid[i] = make([]int, len(secondEdge))
	}

	// Populate in the first row of the grid
	for i, id := range firstEdge {
		grid[0][i] = id
		seen[id] = true
	}

	// Iterate over the grid
	for i := 1; i < len(secondEdge); i++ {
		for j, id := range grid[i-1] {
			unseenConnections := 0
			for _, connId := range lights[id] {
				if seen[connId] {
					continue
				}
				unseenConnections++
				grid[i][j] = connId
				seen[connId] = true
			}
			if unseenConnections > 1 {
				panic(fmt.Errorf("at grid (%d,%d) id: %d had %d unseen connections", i, j, id, unseenConnections))
			}
		}
	}

	// Find the center of the grid
	x := len(grid) / 2
	y := len(grid[0]) / 2

	return fmt.Sprintf("%d", grid[x][y]), nil
}

func Solve2(input iter.Seq[Light], coords []Coord, light int) (string, error) {
	lights := make(map[int][]int)
	for line := range input {
		lights[line.Id] = line.Connections
	}

	// Duplicate connections to ensure all connections are 2 way
	for id, connections := range lights {
		for _, conn := range connections {
			if !slices.Contains(lights[conn], id) {
				lights[conn] = append(lights[conn], id)
			}
		}
	}

	// Search for corners
	corners := make(map[int][]int)
	for id, connections := range lights {
		if len(connections) == 0 {
			return "", fmt.Errorf("light %d has no connections", id)
		}
		if len(connections) == 2 {
			corners[id] = connections
		}
	}

	var firstCorner int
	for id, _ := range corners {
		firstCorner = id
	}

	queue := make([]int, 0)
	shortestDistance := make(map[int]int)
	priorNode := make(map[int]int)

	queue = append(queue, firstCorner)
	shortestDistance[firstCorner] = 0

	for len(queue) > 0 {
		for _, conn := range lights[queue[0]] {
			if _, ok := shortestDistance[conn]; !ok {
				queue = append(queue, conn)
				shortestDistance[conn] = shortestDistance[queue[0]] + 1
				priorNode[conn] = queue[0]
			}
			// We assume the first visit to a node is the shortest and do not check distance
			// on future visits
		}
		queue = queue[1:]
	}

	var secondCorner int
	firstSideLen := len(lights)
	for id, _ := range corners {
		if id == firstCorner {
			continue
		}
		if shortestDistance[id] < firstSideLen {
			secondCorner = id
			firstSideLen = shortestDistance[id]
		}
	}
	var thirdCorner int
	for id, _ := range corners {
		if id == firstCorner || id == secondCorner {
			continue
		}
		if shortestDistance[id] == firstSideLen {
			thirdCorner = id
		}
	}

	// Walk backwards to the first corner
	firstEdge := []int{secondCorner}
	for firstEdge[len(firstEdge)-1] != firstCorner {
		firstEdge = append(firstEdge, priorNode[firstEdge[len(firstEdge)-1]])
	}

	slices.Reverse(firstEdge)

	// Walk backwards to the third corner
	secondEdge := []int{thirdCorner}
	for secondEdge[len(secondEdge)-1] != firstCorner {
		secondEdge = append(secondEdge, priorNode[secondEdge[len(secondEdge)-1]])
	}

	slices.Reverse(secondEdge)

	// Initialize the grid
	grid := make([][]int, len(secondEdge))
	seen := make(map[int]bool)
	for i := range grid {
		grid[i] = make([]int, len(firstEdge))
	}

	// Populate in the first row of the grid
	for i, id := range firstEdge {
		grid[0][i] = id
		seen[id] = true
	}

	// Iterate over the grid
	for i := 1; i < len(secondEdge); i++ {
		for j, id := range grid[i-1] {
			unseenConnections := 0
			for _, connId := range lights[id] {
				if seen[connId] {
					continue
				}
				unseenConnections++
				grid[i][j] = connId
				seen[connId] = true
			}
			if unseenConnections > 1 {
				panic(fmt.Errorf("at grid (%d,%d) id: %d had %d unseen connections", i, j, id, unseenConnections))
			}
		}
	}

	one, _ := FindCoords(grid, 1)
	two, _ := FindCoords(grid, 2)
	three, _ := FindCoords(grid, 3)
	anchors := []Coord{one, two, three}

	var orientation int
	var dx, dy int
	found := false

	for orientation = 0; orientation < 8; orientation++ {
		one := orientCoord(anchors[0], orientation)
		two := orientCoord(anchors[1], orientation)
		three := orientCoord(anchors[2], orientation)

		dx = coords[0].X - one.X
		dy = coords[0].Y - one.Y

		if two.X+dx == coords[1].X && two.Y+dy == coords[1].Y &&
			three.X+dx == coords[2].X && three.Y+dy == coords[2].Y {
			found = true
			break
		}
	}

	if !found {
		return "", fmt.Errorf("no solution found")
	}

	r, _ := FindCoords(grid, light)
	r = orientCoord(r, orientation)
	r.X += dx
	r.Y += dy
	return fmt.Sprintf("%d,%d", r.X, r.Y), nil
}

func FindCoords(grid [][]int, id int) (Coord, error) {
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == id {
				return Coord{X: j, Y: i}, nil
			}
		}
	}
	return Coord{}, fmt.Errorf("id %d not found", id)
}

func TranslateGrid(grid [][]int, deltax int, deltay int) [][]int {
	if deltax < 0 || deltay < 0 {
		panic(fmt.Errorf("deltax: %d and deltay: %d must be greater than zero", deltax, deltay))
	}
	newGrid := make([][]int, len(grid)+deltay)
	for i := range newGrid {
		newGrid[i] = make([]int, len(grid[0])+deltax)
	}

	for i := range grid {
		for j := range grid[0] {
			newGrid[i+deltay][j+deltax] = grid[i][j]
		}
	}
	return newGrid
}

func FlipGridHorizontally(grid [][]int) [][]int {
	newGrid := make([][]int, len(grid))
	for i := range newGrid {
		newGrid[i] = make([]int, len(grid[0]))
	}

	for i := range grid {
		for j := range grid[0] {
			newGrid[i][j] = grid[len(grid)-1-i][j]
		}
	}
	return newGrid
}

func FlipGridVertically(grid [][]int) [][]int {
	newGrid := make([][]int, len(grid))
	for i := range newGrid {
		newGrid[i] = make([]int, len(grid[0]))
	}

	for i := range grid {
		for j := range grid[0] {
			newGrid[i][j] = grid[i][len(grid[0])-1-j]
		}
	}
	return newGrid
}

func RotateGrid90Clockwise(grid [][]int) [][]int {
	newGrid := make([][]int, len(grid[0]))
	for i := range newGrid {
		newGrid[i] = make([]int, len(grid))
	}

	for i := range grid {
		for j := range grid[0] {
			newGrid[j][len(grid)-1-i] = grid[i][j]
		}
	}
	return newGrid
}

func orientCoord(p Coord, orientation int) Coord {
	switch orientation {
	case 0:
		return Coord{X: p.X, Y: p.Y}
	case 1:
		return Coord{X: -p.Y, Y: p.X}
	case 2:
		return Coord{X: -p.X, Y: -p.Y}
	case 3:
		return Coord{X: p.Y, Y: -p.X}
	case 4:
		return Coord{X: -p.X, Y: p.Y}
	case 5:
		return Coord{X: p.X, Y: -p.Y}
	case 6:
		return Coord{X: p.Y, Y: p.X}
	default:
		return Coord{X: -p.Y, Y: -p.X}
	}
}
