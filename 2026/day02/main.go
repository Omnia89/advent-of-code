package main

import (
	"fmt"
	"strings"

	"advent2026/util"
)

func main() {
	data := util.GetRawData("day02")
	// data := util.GetRawTest("day02")

	list := strings.Split(strings.TrimSpace(data), "")

	part1(list)
	part2(list)
}

func part1(data []string) {
	counter := 0

	indexes := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	current := "r"

	for _, next := range data {
		t := indexes[next] - indexes[current]
		if t <= 0 {
			t += 6
		}
		current = next
		counter += t
	}

	fmt.Printf("Part 1: %d\n", counter)
}

func part2(data []string) {
	counter := 0

	instrs := map[string]int{
		"r": 0,
		"o": 0,
		"y": 0,
		"g": 0,
		"b": 0,
		"v": 0,
	}

	for _, i := range data {
		instrs[i] += 1
	}

	counter = 1

	minus := 0

	for _, k := range []string{"r", "v", "b", "g", "y", "o"} {
		minus -= 1
		if instrs[k] != 0 {
			counter += minus
			minus = 0
		}
		counter += instrs[k] * 6
	}

	fmt.Printf("Part 2: %d\n", counter)
}
