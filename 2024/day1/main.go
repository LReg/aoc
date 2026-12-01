package main

import (
	"AOC/h"
	"slices"
)

func main() { h.Run(part1, part2) }

func parse() (left, right []int) {
	for _, l := range h.GetLinesAsSlice() {
		nums := h.ExtrapolateNumbersFromString(l, " ")
		left = append(left, nums[0])
		right = append(right, nums[1])
	}
	return left, right
}

func part1() any {
	left, right := parse()
	slices.Sort(left)
	slices.Sort(right)
	sum := 0
	for i := range left {
		sum += h.Abs(left[i] - right[i])
	}
	return sum
}

func part2() any {
	left, right := parse()
	count := make(map[int]int)
	for _, r := range right {
		count[r]++
	}
	sum := 0
	for _, l := range left {
		sum += l * count[l]
	}
	return sum
}
