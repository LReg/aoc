package main

import (
	"AOC/h"
	"slices"
)

func main() { h.Run(part1, part2) }

type Tuple [2]int



func part1() any {
	lines := h.GetLinesAsSlice()
	numAmount := map[int]int{}
	
	for _, l := range lines {
		nums := h.ExtrapolateNumbersFromString(l, " ")
		n := nums[0]
		numAmount[n]++
	}

	sl := make([]Tuple, 0)
	for num, amount := range numAmount {
		sl = append(sl, Tuple{num, amount})
	}

	slices.SortFunc(sl, func (a, b Tuple) int { return b[1] - a[1]})
	return sl[0][0] * sl[1][0] *  sl[2][0]
}

func part2() any {
	lines := h.GetLinesAsSlice()
	numAmount := map[int]int{}
	
	for _, l := range lines {
		nums := h.ExtrapolateNumbersFromString(l, " ")
		n := nums[0]
		numAmount[n]++
	}
	
	sl := make([]Tuple, 0)
	for num, amount := range numAmount {
		sl = append(sl, Tuple{num, amount})
	}
	
	slices.SortFunc(sl, func (a, b Tuple) int { return b[1] - a[1]})
	return sl[len(sl) - 1][0] * sl[len(sl) - 2][0] *  sl[len(sl) - 3][0]
}
