package main

import (
	"fmt"
	"maps"
	"math"
	"strings"

	"advent2019/util"
)

func main() {
	data := util.GetDataByRow("day14")
	//data := util.GetTestByRow("day14")

	list := parse(data)
	list2 := maps.Clone(list)

	part1(list)
	part2(list2)
}

const (
	ORE  = "ORE"
	FUEL = "FUEL"
)

type Reaction struct {
	in     map[string]int
	out    string
	qty    int
	usedBy []string
}

func parse(data []string) map[string]Reaction {
	reacts := map[string]Reaction{}

	for _, s := range data {
		in, out, _ := strings.Cut(s, " => ")
		ins := strings.Split(in, ", ")

		r := Reaction{
			in: map[string]int{},
		}

		for _, i := range ins {
			qtyS, k, _ := strings.Cut(i, " ")
			r.in[strings.TrimSpace(k)] = util.ToInt(qtyS)
		}
		qtyS, k, _ := strings.Cut(out, " ")

		r.out = strings.TrimSpace(k)
		r.qty = util.ToInt(qtyS)

		reacts[k] = r
	}

	for k, react := range reacts {
		for kk := range react.in {
			r := reacts[kk]
			r.usedBy = append(r.usedBy, k)
			reacts[kk] = r
		}
	}

	return reacts
}

func removeFromArray(arr []string, s string) []string {
	newArray := []string{}
	for _, i := range arr {
		if i != s {
			newArray = append(newArray, i)
		}
	}
	return newArray
}

func orePerFuel(reacts map[string]Reaction, n int) int {
	final := map[string]int{}

	queue := []string{FUEL}
	var step string
	missing := map[string]int{FUEL: n}

	for len(missing) > 0 {
		step, queue = queue[0], queue[1:]
		recipe := reacts[step]

		if len(recipe.usedBy) > 0 {
			queue = append(queue, step)
			continue
		}

		stepQty := missing[step]
		delete(missing, step)

		if _, ok := recipe.in[ORE]; ok {
			final[step] += stepQty
			continue
		}
		nRecipe := int(math.Ceil(float64(stepQty) / float64(recipe.qty)))

		for key, qty := range recipe.in {
			missing[key] += nRecipe * qty
			queue = append(queue, key)
		}

		for k := range reacts {
			r := reacts[k]
			if len(r.usedBy) == 0 {
				continue
			}
			r.usedBy = removeFromArray(r.usedBy, step)
			reacts[k] = r
		}
	}

	ores := 0

	for key, qty := range final {
		oreQty := int(math.Ceil(float64(qty) / float64(reacts[key].qty)))
		ores += oreQty * reacts[key].in[ORE]
	}

	return ores
}

func part1(reacts map[string]Reaction) {
	counter := orePerFuel(reacts, 1)

	fmt.Printf("Part 1: %d\n", counter)
}

func part2(reacts map[string]Reaction) {
	counter := 0

	target := 1000000000000

	one := maps.Clone(reacts)

	low := target / orePerFuel(one, 1)
	high := low

	var t int
	for t < target {
		tMap := maps.Clone(reacts)
		high *= 2
		t = orePerFuel(tMap, high)
	}

	getNext := func(l, h int) int {
		return (l + h) / 2
	}

	results := map[int]int{}
	for {
		n := getNext(low, high)
		tMap := maps.Clone(reacts)
		t = orePerFuel(tMap, n)

		results[n] = t
		over := t > target
		if over {
			if v, ok := results[n-1]; ok && v <= target {
				counter = n - 1
				break
			}
			high = n
		} else {
			if v, ok := results[n+1]; ok && v > target {
				counter = n + 1
				break
			}
			low = n
		}
	}

	fmt.Printf("Part 2: %d\n", counter)
}
