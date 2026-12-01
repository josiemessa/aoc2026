package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"strconv"

	"github.com/josiemessa/aoc2026/pkg/utils"
)

func main() {
	log.SetFlags(0)
	debug := flag.Bool("debug", false, "enable debug logging")
	flag.Parse()
	if !*debug {
		log.SetOutput(io.Discard)
	}

	lines := utils.ReadFileAsLines("input")
	count := make(map[string]int)
	for _, id := range lines {
		count[id]++
	}

	part1(count)
	part2(count)
}

func part1(count map[string]int) {
	maxes := [3]struct {
		val   string
		count int
	}{}

	for id, x := range count {
		if x > maxes[0].count {
			maxes[2] = maxes[1]
			maxes[1] = maxes[0]
			maxes[0] = struct {
				val   string
				count int
			}{id, x}
		} else if x > maxes[1].count {
			maxes[2] = maxes[1]
			maxes[1] = struct {
				val   string
				count int
			}{id, x}
		} else if x > maxes[2].count {
			maxes[2] = struct {
				val   string
				count int
			}{id, x}
		}
	}

	max0, err := strconv.Atoi(maxes[0].val)
	if err != nil {
		panic(err)
	}
	max1, err := strconv.Atoi(maxes[1].val)
	if err != nil {
		panic(err)
	}
	max2, err := strconv.Atoi(maxes[2].val)
	if err != nil {
		panic(err)
	}
	fmt.Println("Part 1:", max0*max1*max2)
}

func part2(count map[string]int) {
	mins := [3]struct {
		val   string
		count int
	}{
		{"", math.MaxInt}, {"", math.MaxInt}, {"", math.MaxInt},
	}

	for id, x := range count {
		if x < mins[0].count {
			mins[2] = mins[1]
			mins[1] = mins[0]
			mins[0] = struct {
				val   string
				count int
			}{id, x}
		} else if x < mins[1].count {
			mins[2] = mins[1]
			mins[1] = struct {
				val   string
				count int
			}{id, x}
		} else if x < mins[2].count {
			mins[2] = struct {
				val   string
				count int
			}{id, x}
		}
	}
	log.Println(mins)

	min0, err := strconv.Atoi(mins[0].val)
	if err != nil {
		panic(err)
	}
	min1, err := strconv.Atoi(mins[1].val)
	if err != nil {
		panic(err)
	}
	min2, err := strconv.Atoi(mins[2].val)
	if err != nil {
		panic(err)
	}
	fmt.Println("Part 2:", min0*min1*min2)
}
