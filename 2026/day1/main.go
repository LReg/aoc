package main

import "AOC/h"

func main() { h.Run(part1, part2) }

func part1() any {
	lines := h.GetLinesAsSlice()
	sum := 0
	for _, l := range lines {
		_ = l
	}
	return sum
}

func part2() any {
	return 0
}
