package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"advent2019/util"
)

func main() {
	data := util.GetRawData("day15")
	//data := util.GetRawTest("day15")

	list := util.StringToIntSlice(data, ",")
	list2 := slices.Clone(list)

	part1(list)
	part2(list2)
}

type Point struct {
	x int
	y int
}

type trackRecord struct {
	toExplore     []int
	backDirection int
}

var directionsMove = []Point{
	{0, -1},
	{0, 1},
	{-1, 0},
	{1, 0},
}

var invertDirection = map[int]int{
	1: 2,
	2: 1,
	3: 4,
	4: 3,
}

func getPoint(p Point, direction int) Point {
	return Point{
		p.x + directionsMove[direction-1].x,
		p.y + directionsMove[direction-1].y,
	}
}

func printMap(pointMap map[Point]int) {
	maxX, maxY := math.MinInt, math.MinInt
	minX, minY := math.MaxInt, math.MaxInt

	for k := range pointMap {
		if k.x > maxX {
			maxX = k.x
		}
		if k.y > maxY {
			maxY = k.y
		}
		if k.x < minX {
			minX = k.x
		}
		if k.y < minY {
			minY = k.y
		}
	}

	maxX = maxX - minX
	maxY = maxY - minY

	grid := make([][]string, maxY+1)
	for i := range grid {
		grid[i] = make([]string, maxX+1)
		for j := range grid[i] {
			grid[i][j] = "█"
		}
	}
	for p, v := range pointMap {
		char := ""
		switch v {
		case 0:
			char = " "
		case 1:
			char = "█"
		case 2:
			char = "@"
		default:
			char = "!"
		}
		if p.y == 0 && p.x == 0 {
			char = "+"
		}
		grid[p.y-minY][p.x-minX] = char
	}
	var sb strings.Builder
	for _, row := range grid {
		sb.WriteString(strings.Join(row, ""))
		sb.WriteString("\n")
	}

	fmt.Println("-----------------------------------------------")
	fmt.Println(sb.String())
}

func getRoomMap(data []int) map[Point]int {
	intcode := NewIntcodeArray(data, []int{}, false)

	roomMap := map[Point]int{}

	walker := Point{0, 0}

	trackMap := map[Point]trackRecord{}
	trackMap[walker] = trackRecord{[]int{1, 2, 3, 4}, 0}

	roomMap[walker] = 0

	lastInput := 0

	getNextDirection := func() (int, bool) {
		var d int
		track := trackMap[walker]
		for len(track.toExplore) > 0 {
			d, track.toExplore = track.toExplore[0], track.toExplore[1:]
			if _, ok := roomMap[getPoint(walker, d)]; !ok {
				trackMap[walker] = track
				return d, true
			}
		}
		trackMap[walker] = track
		return 0, false
	}

	firstMove := true
movingLoop:
	for {
		if firstMove {
			d, ok := getNextDirection()
			if !ok {
				panic("DA FAK!?")
			}
			intcode.inputArray = append(intcode.inputArray, d)
			lastInput = d
			firstMove = false
		}

		if len(intcode.outputArray) > 0 {
			o := intcode.outputArray[0]
			intcode.outputArray = []int{}

			switch o {
			case 0:
				// wall
				wall := getPoint(walker, lastInput)
				roomMap[wall] = 1
				t, ok := getNextDirection()
				if !ok {
					// backtrack
					track, okT := trackMap[walker]
					if !okT || track.backDirection == 0 {
						break movingLoop
					}
					intcode.inputArray = append(intcode.inputArray, track.backDirection)
					lastInput = track.backDirection
					continue
				}
				intcode.inputArray = append(intcode.inputArray, t)
				lastInput = t
			case 1, 2:
				// moved
				// oxygen
				newPosition := getPoint(walker, lastInput)
				tile := 0
				if o == 2 {
					tile = 2
				}
				roomMap[newPosition] = tile
				if _, ok := trackMap[newPosition]; !ok {
					trackMap[newPosition] = trackRecord{[]int{1, 2, 3, 4}, invertDirection[lastInput]}
				}
				walker = newPosition

				t, ok := getNextDirection()
				if !ok {
					// backtrack immediately
					track, okT := trackMap[walker]
					if !okT || track.backDirection == 0 {
						break movingLoop
					}
					intcode.inputArray = append(intcode.inputArray, track.backDirection)
					lastInput = track.backDirection
					continue
				}
				intcode.inputArray = append(intcode.inputArray, t)
				lastInput = t
			}
		}

		if intcode.next() {
			break movingLoop
		}
	}
	return roomMap
}

func part1(data []int) {
	counter := 0

	roomMap := getRoomMap(data)

	//printMap(roomMap)

	visited := map[Point]bool{{0, 0}: true}
	distances := map[Point]int{{0, 0}: 0}

	var p Point
	queue := []Point{{0, 0}}

	for len(queue) > 0 {
		p, queue = queue[0], queue[1:]

		if roomMap[p] == 2 {
			counter = distances[p]
			break
		}
		visited[p] = true

		for _, d := range directionsMove {
			nP := Point{p.x + d.x, p.y + d.y}

			val, ok := roomMap[nP]

			if visited[nP] || !ok || val == 1 {
				continue
			}
			visited[nP] = true
			distances[nP] = distances[p] + 1
			queue = append(queue, nP)
		}

	}

	fmt.Printf("Part 1: %d\n", counter)
}

func part2(data []int) {
	counter := 0

	roomMap := getRoomMap(data)

	//printMap(roomMap)

	var start Point
	for p, v := range roomMap {
		if v == 2 {
			start = p
			break
		}
	}

	visited := map[Point]bool{start: true}
	distances := map[Point]int{start: 0}
	maxDist := 0

	var p Point
	queue := []Point{start}

	for len(queue) > 0 {
		p, queue = queue[0], queue[1:]

		visited[p] = true

		for _, d := range directionsMove {
			nP := Point{p.x + d.x, p.y + d.y}

			val, ok := roomMap[nP]

			if visited[nP] || !ok || val == 1 {
				continue
			}
			visited[nP] = true
			distances[nP] = distances[p] + 1
			if distances[p]+1 > maxDist {
				maxDist = distances[p] + 1
			}
			queue = append(queue, nP)
		}

	}

	counter = maxDist

	fmt.Printf("Part 2: %d\n", counter)
}
