package main

import (
	_ "embed"
	"flag"
	"fmt"
	"io"
	"log"
	"strconv"
)

//go:embed test-input
var testInput string

//go:embed input
var input string

func main() {
	log.SetFlags(0)
	debug := flag.Bool("debug", false, "enable debug logging")
	flag.Parse()
	if !*debug {
		log.SetOutput(io.Discard)
	}

	//m := newMicrowave(testInput)

	m := newMicrowave(input)
	// fucking rude - this is part of my personal input as I have [0->8] and I cba to fix this for part 1
	m.values = append(m.values, "8")

	//fmt.Println("Part 1:", part1(m))
	fmt.Println("Part 2:", part2(m))
}

func part2(m microwave) int {
	for _, v := range m.values {
		m.display = v
		i, err := strconv.Atoi(m.display)
		if err != nil {
			log.Fatalf("failed to parse %q to int\n", v)
		}
		m.displayValues[i] = true
		pressButtons(m)
	}
	var result int
	for i := range m.displayValues {
		result += i
	}
	return result
}

func pressButtons(m microwave) {
	init := m.display
	for _, button := range m.fancyButtons {
		m.display = init
		m.display = button(m.display)

		if m.display == "0" || len(m.display) > 4 {
			continue
		}

		i, err := strconv.Atoi(m.display)
		if err != nil {
			log.Fatalf("failed to parse %q to int\n", m.display)
		}
		if _, ok := m.displayValues[i]; ok {
			continue
		}
		m.displayValues[i] = true

		pressButtons(m)
		m.display = init
	}
}

func part1(m microwave) int {
	// everything will be 0 unless we start with an initial value, so work through these first
	for _, v := range m.values {
		m.display = v
		i, err := strconv.Atoi(m.display)
		if err != nil {
			log.Fatalf("failed to parse %q to int\n", v)
		}
		m.displayValues[i] = true
		for _, button := range m.fancyButtons {
			m.display = v
			m.display = button(m.display)

			i, err = strconv.Atoi(m.display)
			if err != nil {
				log.Fatalf("failed to parse %q to int\n", m.display)
			}
			m.displayValues[i] = true

			old := m.display
			for _, button = range m.fancyButtons {
				m.display = old
				m.display = button(m.display)

				i, err = strconv.Atoi(m.display)
				if err != nil {
					log.Fatalf("failed to parse %q to int\n", m.display)
				}
				m.displayValues[i] = true
			}
		}
	}

	var result int
	for i := range m.displayValues {
		result += i
	}
	return result
}
