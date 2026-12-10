package main

import (
	"fmt"
	"slices"
	"strings"

	"advent2026/util"
)

func main() {
	data := util.GetDataByRow("day06")
	// data := util.GetTestByRow("day06")

	cons := parse(data)

	grid := buildGrid(cons)
	part1(grid)
	part2(grid)
}

func parse(data []string) map[int][]int {
	connections := map[int][]int{}
	for _, s := range data {
		left, cnStr, _ := strings.Cut(s, "-")
		cons := util.StringToIntSlice(cnStr, ",")
		for _, c := range cons {
			l := util.ToInt(left)
			connections[l] = append(connections[l], c)
			connections[c] = append(connections[c], l)
		}
	}
	return connections
}

func getNear(connections map[int][]int, placed map[int]bool, nears []int) []int {
	r := []int{}
outerLoop:
	for k, cons := range connections {
		if placed[k] {
			continue
		}
		for _, n := range nears {
			if !slices.Contains(cons, n) {
				continue outerLoop
			}
		}
		r = append(r, k)
	}
	return r
}

func buildGrid(connections map[int][]int) [][]int {
	topRight := 0
	topLeft := 0
	bottomLeft := 0
	for n, cons := range connections {
		if len(cons) == 2 {
			topLeft = n
			break
		}
	}

	current := topLeft

	grid := [][]int{{current}}
	placed := map[int]bool{current: true}

	// first: upper side
upperLoop:
	for {
		cons := connections[current]
		for _, n := range cons {
			if placed[n] {
				continue
			}
			if len(connections[n]) == 3 {
				grid[0] = append(grid[0], n)
				current = n
				placed[n] = true
				continue upperLoop
			}
			if len(connections[n]) == 2 {
				// found angle
				grid[0] = append(grid[0], n)
				current = topLeft
				placed[n] = true
				topRight = n
				break upperLoop
			}
		}
	}

	row := 1

	// second: left side
leftLoop:
	for {
		if len(grid) == row {
			grid = append(grid, make([]int, len(grid[0])))
		}
		cons := connections[current]
		for _, n := range cons {
			if placed[n] {
				continue
			}
			if len(connections[n]) == 3 {
				grid[row][0] = n
				current = n
				placed[n] = true
				row++
				continue leftLoop
			}
			if len(connections[n]) == 2 {
				// found angle
				grid[row][0] = n
				current = topRight
				bottomLeft = n
				placed[n] = true
				break leftLoop
			}
		}
	}

	// third: right side
	column := len(grid[0]) - 1
	row = 1
rightLoop:
	for {
		cons := connections[current]
		for _, n := range cons {
			if placed[n] {
				continue
			}
			if len(connections[n]) == 3 {
				grid[row][column] = n
				current = n
				placed[n] = true
				row++
				continue rightLoop
			}
			if len(connections[n]) == 2 {
				// found angle
				grid[row][column] = n
				current = bottomLeft
				placed[n] = true
				break rightLoop
			}
		}
	}

	row = len(grid) - 1
	column = 1
	// last: bottom side
bottomLoop:
	for {
		cons := connections[current]
		for _, n := range cons {
			if placed[n] {
				continue
			}
			if len(connections[n]) == 3 {
				grid[row][column] = n
				current = n
				placed[n] = true
				column++
				continue bottomLoop
			}
			if len(connections[n]) == 2 {
				// found angle
				grid[row][column] = n
				placed[n] = true
				break bottomLoop
			}
		}
		// the last corner is already placed
		break
	}

	for y := 1; y < len(grid)-1; y++ {
		for x := 1; x < len(grid[0])-1; x++ {
			if grid[y][x] != 0 {
				continue
			}
			n := getNear(connections, placed, []int{grid[y-1][x], grid[y][x-1]})
			if len(n) == 0 {
				panic("dafaq")
			}
			if len(n) > 1 {
				panic("multi dafaq")
			}
			grid[y][x] = n[0]
			placed[n[0]] = true
		}
	}
	return grid
}

func part1(grid [][]int) {
	counter := 0

	halfY := (len(grid) / 2) + 1
	halfX := (len(grid[0]) / 2) + 1

	counter = grid[halfY-1][halfX-1]

	fmt.Printf("Part 1: %d\n", counter)
}

func rotateClockwise(grid [][]int) [][]int {
	newGrid := make([][]int, len(grid[0]))
	for i := range newGrid {
		newGrid[i] = make([]int, len(grid))
	}
	for y := range newGrid {
		for x := range newGrid[y] {
			newGrid[y][x] = grid[len(grid)-1-x][y]
		}
	}
	return newGrid
}
func mirror(grid [][]int) [][]int {
	newGrid := make([][]int, len(grid[0]))
	for i := range newGrid {
		newGrid[i] = make([]int, len(grid))
	}
	for y := range newGrid {
		for x := range newGrid[y] {
			newGrid[y][x] = grid[x][y]
		}
	}
	return newGrid
}

func findId(grid [][]int, id int) (x, y int) {
	for yy, row := range grid {
		xx := slices.Index(row, id)
		if xx != -1 {
			return xx, yy
		}
	}
	return -1, -1
}

func part2(grid [][]int) {
	counter := ""

	p1X, p1Y := 47, 30
	p2X, p2Y := 29, 59
	p3X, p3Y := 56, 35

	x1, y1 := 0, 0

outerLoop:
	for range 2 {
		for range 4 {
			x1, y1 = findId(grid, 1)

			x2 := x1 - (p1X - p2X)
			y2 := y1 - (p1Y - p2Y)

			x3 := x1 - (p1X - p3X)
			y3 := y1 - (p1Y - p3Y)

			if x2 < 0 || y2 < 0 || x3 < 0 || y3 < 0 || y2 >= len(grid) || y3 >= len(grid) || x2 >= len(grid[0]) || x3 >= len(grid[0]) {
				grid = rotateClockwise(grid)
				continue
			}

			if grid[y2][x2] == 2 && grid[y3][x3] == 3 {
				break outerLoop
			}
			grid = rotateClockwise(grid)
		}
		grid = mirror(grid)
	}

	fX, fY := findId(grid, 2026)
	counter = fmt.Sprintf("%d,%d", p1X+fX-x1, p1Y+fY-y1)

	fmt.Printf("Part 2: %s\n", counter)
}
