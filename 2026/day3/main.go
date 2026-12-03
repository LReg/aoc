package main

import (
	"AOC/h"
	"math"
)

const (
	TREE = '#'
	GROUND = '.'
)

func main() { h.Run(part1, part2) }

func partOfSquares(g h.Grid, p h.Point) int {
	w := g.Width()
	he := g.Height()
	maxDist := int(math.Min(float64(w-p.X), float64(he-p.Y)))
	squares := 0
	for i := range maxDist {
		if i == 0 {
			continue
		}
		if g.At(h.Point { X: p.X + i, Y: p.Y + i}) == TREE &&
		g.At(p.RelativeN(h.EAST, i)) == TREE &&
		g.At(p.RelativeN(h.SOUTH, i)) == TREE {
			squares++
		}
	}
	return squares
}
func partOfSquaresRot(g h.Grid, p h.Point, rot int) int {
	w := g.Width()
	he := g.Height()
	maxDist := int(math.Max(float64(w-p.X), float64(he-p.Y)))
	squares := 0
	for i := range maxDist {
		if i == 0 || rot >= i{
			continue
		}
		if g.AtSafeElse(h.Point { X: p.X + i - rot*2, Y: p.Y + i}, GROUND) == TREE &&
		g.AtSafeElse(h.Point { X: p.X + i - rot, Y: p.Y + rot}, GROUND) == TREE &&
		g.AtSafeElse(h.Point { X: p.X - rot, Y: p.Y + i - rot }, GROUND) == TREE {
			squares++
		}
	}
	return squares
}

func part1() any {
	lines := h.GetLinesAsSlice()
	grid := h.ConvertLinesToGrid(lines)

	sum := 0
	grid.ForEachPoint(func (p h.Point) {
		if grid.At(p) == TREE {
			sum+=partOfSquares(grid, p)
		}
	})
	
	return sum
}

func part2() any {
	lines := h.GetLinesAsSlice()
	grid := h.ConvertLinesToGrid(lines)

	sum := 0
	grid.ForEachPoint(func (p h.Point) {
		if grid.At(p) == TREE {
			for rot := range grid.Width() {
				sum+=partOfSquaresRot(grid, p, rot)
			}
		}
	})
	
	return sum
}
