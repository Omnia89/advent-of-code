package main

import (
	"container/heap"
	"fmt"
	"strconv"
	"strings"

	"advent2026/util"
)

func main() {
	data := util.GetRawData("day05")
	// data := util.GetRawTest("day05")

	list := parse(data)

	part1(list)
	part2(list)
}

type opType int

const (
	SET opType = iota
	MULT
	DIV
	SUBST
	OCT
	DEL
)

type operation struct {
	str    string
	op     opType
	value1 int
	value2 int
}

func parse(data string) []operation {
	ops := []operation{}

	for _, raw := range strings.Split(data, " ") {
		raw = strings.TrimSpace(raw)
		s := raw[1 : len(raw)-1]

		if s == "oct" {
			ops = append(ops, operation{raw, OCT, 0, 0})
			continue
		}
		if s == "bksp" {
			ops = append(ops, operation{raw, DEL, 0, 0})
			continue
		}
		if s[0] == '*' {
			ops = append(ops, operation{raw, MULT, util.ToInt(s[1:]), 0})
			continue
		}
		if s[0] == '/' {
			ops = append(ops, operation{raw, DIV, util.ToInt(s[1:]), 0})
			continue
		}
		if strings.Contains(s, "->") {
			left, right, _ := strings.Cut(s, "->")
			ops = append(ops, operation{raw, SUBST, util.ToInt(left), util.ToInt(right)})
			continue
		}
		ops = append(ops, operation{raw, SET, util.ToInt(s), 0})
	}

	return ops
}

func runOp(display int, op operation) int {
	switch op.op {
	case SET:
		if display == 0 {
			return op.value1
		}
		return display*10 + op.value1
	case MULT:
		return display * op.value1
	case DIV:
		return display / op.value1
	case SUBST:
		return util.ToInt(strings.ReplaceAll(strconv.Itoa(display), strconv.Itoa(op.value1), strconv.Itoa(op.value2)))
	case DEL:
		return display / 10
	case OCT:
		o := 0
		t := display
		i := 1
		for {
			if t < 8 {
				o += i * t
				break
			}
			o += (t % 8) * i
			t /= 8

			i *= 10
		}

		return o
	}
	return display
}

func part1(data []operation) {
	counter := 0

	values := map[int]bool{}

	for i := range data {
		d1 := 0
		d1 = runOp(d1, data[i])
		values[d1] = true
		for j := range data {
			d2 := d1
			d2 = runOp(d2, data[j])
			values[d2] = true
			for k := range data {
				d3 := d2
				d3 = runOp(d2, data[k])
				values[d3] = true
			}
		}
	}

	for k := range values {
		counter += k
	}

	fmt.Printf("Part 1: %d\n", counter)
}

// 1401728960: too high
func part2(data []operation) {
	counter := 0

	queue := make(DisplayQueue, 0)
	heap.Init(&queue)

	for _, o := range data {
		nD := runOp(0, o)
		if nD != 0 {
			heap.Push(&queue, &Display{0, 0, o})
		}
	}

	values := map[int]bool{}
	for queue.Len() > 0 {
		d := heap.Pop(&queue).(*Display)
		nD := runOp(d.value, d.nextButton)
		if nD >= 10000 {
			continue
		}
		values[nD] = true
		for _, o := range data {
			nn := runOp(nD, o)
			if nn < 10000 && !values[nn] {
				values[nn] = true
				heap.Push(&queue, &Display{nD, d.buttonPressed + 1, o})
			}
		}
	}

	for k := range values {
		counter += k
	}

	fmt.Printf("Part 2: %d\n", counter)
}
