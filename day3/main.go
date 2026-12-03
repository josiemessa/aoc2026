package main

import (
	"flag"
	"fmt"
	"io"
	"log"

	"github.com/josiemessa/aoc2026/pkg/fastgraph"
	"github.com/josiemessa/aoc2026/pkg/utils"
)

var grid fastgraph.Grid

func main() {
	log.SetFlags(0)
	debug := flag.Bool("debug", false, "enable debug logging")
	flag.Parse()
	if !*debug {
		log.SetOutput(io.Discard)
	}

	lines := utils.ReadFileAsLines("input")
	fmt.Println("Lines:", len(lines))

	grid = makeGrid(lines)
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() (result int) {
	// only look right and down for squares so we don't double account
	// don't need to look at the far edges because they can't be the top left corner of a square
	for i := uint(0); i < grid.NumCols-1; i++ {
		for j := uint(0); j < grid.NumRows-1; j++ {
			cell := fastgraph.GridCoord{X: i, Y: j}
			if grid.GetCellTile(cell) == 0 {
				continue
			}
			// found a tree!
			result += countSquares(cell)

		}
	}
	return result
}

func part2() (result int) {
	// don't need to look at the far edges because they can't be the top left corner of a square
	for i := uint(0); i < grid.NumCols-1; i++ {
		for j := uint(0); j < grid.NumRows-1; j++ {
			cell := fastgraph.GridCoord{X: i, Y: j}
			if grid.GetCellTile(cell) == 0 {
				continue
			}
			// found a tree!
			result += countSquaresAndDiamonds(cell)

		}
	}
	return result
}

func countSquares(c fastgraph.GridCoord) (result int) {
	for i := c.X + 1; i < grid.NumCols; i++ {
		if grid.GetCellTile(fastgraph.GridCoord{X: i, Y: c.Y}) == 1 {
			distance := i - c.X
			// check if the other two corners are also trees
			if grid.GetCellTile(fastgraph.GridCoord{X: i, Y: c.Y + distance}) == 1 &&
				grid.GetCellTile(fastgraph.GridCoord{X: c.X, Y: c.Y + distance}) == 1 {
				result++
			}

		}
	}
	return result
}

func countSquaresAndDiamonds(c fastgraph.GridCoord) (result int) {
	// what is the maximum distance I need to check for a square? No point looking further than that...
	for j := c.Y; j < grid.NumRows; j++ {
		for i := c.X + 1; i < grid.NumCols; i++ {
			// next clockwise
			newCell := fastgraph.GridCoord{X: i, Y: j}
			if grid.GetCellTile(newCell) == 0 {
				continue
			}

			distX := i - c.X
			distY := j - c.Y

			// check if the other two corners are also trees
			if grid.GetCellTile(fastgraph.GridCoord{X: i - distY, Y: j + distX}) == 1 &&
				grid.GetCellTile(fastgraph.GridCoord{X: c.X - distY, Y: c.Y + distX}) == 1 {
				result++
			}
		}
	}
	return result
}

func makeGrid(in []string) fastgraph.Grid {
	return fastgraph.LinesToGrid(in, 8,
		func(r rune) uint8 {
			if r == '#' {
				return 1
			}
			return 0
		}, func(b uint8) rune {
			if b == 1 {
				return '#'
			}
			return '.'
		})
}
