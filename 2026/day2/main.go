package main

import (
	"AOC/h"
	"fmt"
	"strings"
)

func main() { h.Run(part1, part2) }

var pattern = "roygbv"
type Position struct { P int; R rune }
var dists = map[rune]map[rune] int {}
func calculateDists() {
	for _, x := range pattern {
		dists[x] = map[rune]int{}
		for _, y := range pattern {
			dists[x][y] = distFill(x, y)
		}
	}
}
func distFill(x, y rune) int {
	doublePattern := pattern + pattern
	first := strings.IndexRune(doublePattern, x)
	second := strings.IndexRune(doublePattern[first:], y)
	if second == 0 {
		return 6
	}
	return second
}

func dist(x, y rune) int {
	return dists[x][y]
}

func part1() any {
	calculateDists()
	lines := h.GetLinesAsSlice()
	input := lines[0]
	pos := Position {0,  rune(pattern[0])}
	for _, i := range input {
		d := dist(pos.R, i)
		fmt.Println("dist: ", d)
		pos = Position {pos.P + d, i}
	}
	return pos.P
}

func part2() any {
	calculateDists()
	lines := h.GetLinesAsSlice()
	input := lines[0]

	left := map[rune] int {}
	for _, r := range input {
		left[r]++
	}
	
	pos := Position {0,  rune(pattern[0])}
	for _ = range len(input){
		var highestDistRune rune
		highestDist := 0
		for _, rcr := range pattern {
			if left[rcr] == 0 {
				continue
			}
			d := dist(pos.R, rcr)
			if d > highestDist {
				highestDistRune = rcr
				highestDist = d
			}
		}
		left[highestDistRune]--
		pos = Position {pos.P + highestDist, highestDistRune}
	}
	return pos.P
}
