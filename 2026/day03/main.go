package main

import (
	"fmt"

	"advent2026/util"
)

func main() {
	data := util.GetDataByRow("day03")
	// data := util.GetTestByRow("day03")

	part1(data)
	part2(data)
}

func part1(data []string) {
	counter := 0

	for y, row := range data {
		for x, c := range row {
			if c == '#' {
				// vertical scan
				for nY := y + 1; nY < len(data); nY++ {
					if data[nY][x] == '#' {
						nX := x + nY - y
						if nX < len(row) && data[y][nX] == '#' && data[nY][nX] == '#' {
							counter++
						}
					}
				}
			}
		}
	}

	fmt.Printf("Part 1: %d\n", counter)
}

func part2(data []string) {
	counter := 0

	for y, row := range data {
		for x, c := range row {
			if c == '#' {
				for innerY := y; innerY < len(data); innerY++ {
					for innerX := x + 1; innerX < len(row); innerX++ {
						if data[innerY][innerX] == '#' {
							blX := x - util.IntAbs(innerY-y)
							blY := y + util.IntAbs(innerX-x)

							brX := blX + util.IntAbs(blY-y)
							brY := blY + util.IntAbs(x-blX)

							if blX >= 0 && blY < len(data) && brY < len(data) && blX < len(row) && brX < len(row) && data[blY][blX] == '#' && data[brY][brX] == '#' {
								counter++
							}
						}
					}
				}
			}
		}
	}

	fmt.Printf("Part 2: %d\n", counter)
}
