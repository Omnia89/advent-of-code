package main

import (
	"fmt"
	"slices"
	"strconv"

	"advent2019/util"
)

func main() {
	data := util.GetRawData("day16")
	// data := util.GetRawTest("day16")

	list := util.StringToIntSlice(data, "")

	part1(list)
	part2(list)
}

var pattern = []int{0, 1, 0, -1}

func getPatternMulti(targetIndex, numPosition int) int {
	realIndex := (numPosition + 1) / (targetIndex + 1)

	return pattern[realIndex%4]
}

func part1(data []int) {
	counter := 0

	step := slices.Clone(data)

	for range 100 {
		newStep := make([]int, len(step))
		for targetPosition := range newStep {
			n := 0
			for position, d := range step {
				n += d * getPatternMulti(targetPosition, position)
			}
			newStep[targetPosition] = util.IntAbs(n % 10)
		}
		step = newStep
	}

	// first 8 digits
	counter, err := strconv.Atoi(util.IntJoin(step[0:8], ""))
	if err != nil {
		panic(util.IntJoin(step[0:8], ""))
	}
	fmt.Printf("Part 1: %d\n", counter)
}

func part2(data []int) {
	counter := 0

	fmt.Printf("Part 2: %d\n", counter)
}
