package main

import (
	"AOC/h"
	"slices"
)

func main() { h.Run(part1, part2) }

func part1() any {
	sum := 0
	for _, l := range h.GetLinesAsSlice() {
		if valid, _ := isValid(h.ExtrapolateNumbersFromString(l, " ")); valid {
			sum++
		}
	}
	return sum
}

func part2() any {
	sum := 0
	for _, l := range h.GetLinesAsSlice() {
		nums := h.ExtrapolateNumbersFromString(l, " ")
		if valid, _ := isValid(nums); valid {
			sum++
			continue
		}
		for i := range nums {
			// slices.Delete verändert das Original, daher vorher klonen
			if valid, _ := isValid(slices.Delete(slices.Clone(nums), i, i+1)); valid {
				sum++
				break
			}
		}
	}
	return sum
}

func isValid(nums []int) (bool, int) {
	inc := nums[0] < nums[1]
	for i := 0; i+1 < len(nums); i++ {
		rawDiff := nums[i] - nums[i+1]
		diff := h.Abs(rawDiff)

		if diff < 1 || diff > 3 {
			return false, i
		} else if rawDiff > 0 && inc {
			return false, i
		} else if rawDiff < 0 && !inc {
			return false, i
		}
	}
	return true, -1
}
