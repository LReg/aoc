package main

import (
	"AOC/h"
	"slices"
	"strconv"
)

func main() { h.Run(part1, part2) }

// elves liefert die Kalorien-Summen pro Elf, aufsteigend sortiert.
func elves() []int {
	elves := make([]int, 0)
	cals := 0
	for _, l := range h.GetLinesAsSlice() {
		n, err := strconv.Atoi(l)
		if err != nil {
			elves = append(elves, cals)
			cals = 0
			continue
		}
		cals += n
	}
	elves = append(elves, cals)
	slices.Sort(elves)
	return elves
}

func part1() any {
	e := elves()
	return e[len(e)-1]
}

func part2() any {
	e := elves()
	return h.SumIntSl(e[len(e)-3:])
}
