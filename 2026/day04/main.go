package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"advent2026/util"
)

func main() {
	data := util.GetDataByRow("day04")
	//data := util.GetTestByRow("day04")

	part1(data)
	part2(data)
}

func getCombinations(row string) []string {
	values := []string{}

	idx := strings.Index(row, "?")
	if idx == -1 {
		values = append(values, row)
	} else {
		for _, c := range []string{"r", "o", "y", "g", "b", "v"} {
			temp := fmt.Sprintf("%s%s%s", row[:idx], c, row[util.IntMin(idx+1, len(row)):])
			values = append(values, getCombinations(temp)...)
		}
	}

	return values
}

func toRegex(row string) *regexp.Regexp {
	re := regexp.MustCompile(strings.ReplaceAll(row, "?", "."))
	return re
}

func getPrintValue(row string) int {
	for i := 1; i <= len(row); i++ {
		for _, s := range getCombinations(row[:i]) {
			times := len(row) / len(s)
			if len(row)%len(s) != 0 {
				times++
			}
			label := strings.Repeat(s, times)
			re := toRegex(row)
			if re.MatchString(label) {
				return len(s)
			}
		}
	}
	return 0
}

func part1(data []string) {
	counter := 0

	for _, row := range data {
		counter += getPrintValue(row)
	}

	fmt.Printf("Part 1: %d\n", counter)
}

func part2(data []string) {
	counter := 0

	sb := &strings.Builder{}
	for _, r := range data {
		sb.WriteString(r)
	}
	realBarcode := sb.String()

nLoop:
	for n := 1; n <= len(realBarcode); n++ {
		values := make([][]string, n)
		for x := 0; x < len(realBarcode); x += n {
			for i, s := range realBarcode[x:util.IntMin(x+n, len(realBarcode))] {
				if s != '?' {
					if !slices.Contains(values[i], string(s)) {
						values[i] = append(values[i], string(s))
					}
					if len(values[i]) > 1 {
						continue nLoop
					}
				}
			}
		}
		counter = n
		break
	}

	fmt.Printf("Part 2: %d\n", counter)
}
