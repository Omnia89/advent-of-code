package main

import "slices"

type Display struct {
	value         int
	buttonPressed int
	nextButton    operation
}

type DisplayQueue []*Display

func (dq DisplayQueue) Len() int {
	return len(dq)
}

func (dq DisplayQueue) Less(i, j int) bool {
	if dq[i].value == dq[j].value {
		return dq[i].buttonPressed > dq[j].buttonPressed
	}
	return dq[i].value > dq[j].value
}

func (dq DisplayQueue) Swap(i, j int) {
	dq[i], dq[j] = dq[j], dq[i]
}

func (dq *DisplayQueue) Push(x any) {
	item := x.(*Display)
	if slices.Contains(*dq, item) {
		return
	}
	*dq = append(*dq, item)
}

func (dq *DisplayQueue) Pop() any {
	old := *dq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*dq = old[0 : n-1]
	return item
}
