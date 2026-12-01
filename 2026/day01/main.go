package main

import (
	"fmt"
	"maps"
	"slices"

	"advent2026/util"
)

func main() {
	data := util.GetRawData("day01")
	// data := util.GetRawTest("day01")

	list := util.StringToIntSlice(data, "\n")

	part1(list)
	part2(list)
}

func part1(data []int) {
	counter := 0

	values := map[int]int{}

	for _, d := range data {
		values[d] += 1
	}

	uniq := slices.Collect(maps.Keys(values))

	slices.SortFunc(uniq, func(a, b int) int {
		aF := values[a]
		bF := values[b]
		if bF > aF {
			return 1
		} else if bF < aF {
			return -1
		}
		return 0
	})

	counter = uniq[0] * uniq[1] * uniq[2]

	fmt.Printf("Part 1: %d\n", counter)
}

func part2(data []int) {
	counter := 0

	values := map[int]int{}

	for _, d := range data {
		values[d] += 1
	}

	uniq := slices.Collect(maps.Keys(values))

	slices.SortFunc(uniq, func(a, b int) int {
		aF := values[a]
		bF := values[b]
		if bF > aF {
			return -1
		} else if bF < aF {
			return 1
		}
		return 0
	})

	counter = uniq[0] * uniq[1] * uniq[2]
	fmt.Printf("Part 2: %d\n", counter)
}
