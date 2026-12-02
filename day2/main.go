package main

import (
	"flag"
	"fmt"
	"io"
	"log"

	"github.com/josiemessa/aoc2026/pkg/utils"
)

var waypoints = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}
var waypointsOrdered = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func main() {
	log.SetFlags(0)
	debug := flag.Bool("debug", false, "enable debug logging")
	flag.Parse()
	if !*debug {
		log.SetOutput(io.Discard)
	}

	lines := utils.ReadFileAsLines("input")
	// in the actual problem this is only one line but for the tests we will do it multiple times
	for i, line := range lines {
		fmt.Println("Line:", i+1)
		part1(line)
		part2(line)
	}
}

func part1(instructions string) {
	var (
		currentPos int
		result     int
	)

	for _, i := range instructions {
		result += calculateDistance(currentPos, i)
		currentPos = waypoints[i]

		log.Printf("Current Pos: %s, Waypoint: %s, Result: %d", string(waypointsOrdered[currentPos]), string(i), result)
	}

	println(result)
}

func calculateDistance(currentPos int, nextPos rune) (result int) {
	if currentPos < waypoints[nextPos] {
		result = waypoints[nextPos] - currentPos
	} else {
		result = 6 - currentPos + waypoints[nextPos]
	}
	return result
}

func part2(instructions string) {
	counts := make(map[rune]int)
	for _, r := range instructions {
		counts[r]++
	}
	optimised := []rune{'r', 'v', 'b', 'g', 'y', 'o'}
	var (
		currentPos = 0
		result     int
	)

	for _, r := range optimised {
		if _, ok := counts[r]; !ok {
			continue
		}
		// move to the next waypoint
		result += calculateDistance(currentPos, r)
		// all the rest will be 6s
		result += (counts[r] - 1) * 6

		log.Printf("Current Pos: %s, Waypoint: %s, Count: %d, Result: %d", string(waypointsOrdered[currentPos]), string(r), counts[r], result)
		currentPos = waypoints[r]
	}
	println(result)
}
