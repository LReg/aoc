package main

import (
	"AOC/h"
	"fmt"
)

func main() { h.Run(part1, part2) }

func part1() {
	sum := 0
	lines := h.GetLinesAsSlice()
	grid := h.ConvertLinesToGrid(lines)
	_ = grid // TODO: Tag unfertig

	fmt.Println(sum)
}

func part2() {

}
