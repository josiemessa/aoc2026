package main

import (
	"log"
	"strconv"
	"strings"
)

type microwave struct {
	display       string
	fancyButtons  []fancyButton
	values        []string
	displayValues map[int]bool
}

type fancyButton func(string) string

func newMicrowave(line string) microwave {
	m := microwave{
		display:       "0",
		fancyButtons:  make([]fancyButton, 0),
		values:        make([]string, 0),
		displayValues: make(map[int]bool),
	}

	for button := range strings.SplitSeq(line, " ") {
		button = strings.Trim(button, "[]")
		var f fancyButton
		switch {
		case len(button) == 1:
			f = appendInput(button)
			m.values = append(m.values, button)
		case strings.HasPrefix(button, "*"):
			a, err := strconv.Atoi(strings.TrimPrefix(button, "*"))
			if err != nil {
				log.Fatalf("Failed to parse %s into int", button)
			}
			f = mult(a)
		case strings.HasPrefix(button, "/"):
			a, err := strconv.Atoi(strings.TrimPrefix(button, "/"))
			if err != nil {
				log.Fatalf("Failed to parse %s into int", button)
			}
			f = div(a)
		case button == "oct":
			f = oct()
		case button == "bksp":
			f = bksp()
		default:
			split := strings.Split(button, "->")
			f = replace(split[0], split[1])
		}
		m.fancyButtons = append(m.fancyButtons, f)
	}
	return m
}

func oct() fancyButton {
	return func(display string) string {
		i, err := strconv.ParseInt(display, 10, 64)
		if err != nil {
			log.Fatalf("Failed to parse %s into int", display)
		}
		return strconv.FormatInt(i, 8)
	}
}

func bksp() fancyButton {
	return func(display string) string {
		if len(display) <= 1 || display == "0" {
			return "0"
		}
		return display[:len(display)-1]
	}
}

func appendInput(input string) fancyButton {
	return func(display string) string {
		if display == "0" {
			return input
		}
		return display + input
	}
}

func mult(input int) fancyButton {
	return func(display string) string {
		i, err := strconv.Atoi(display)
		if err != nil {
			log.Fatalf("Failed to parse %s into int", display)
		}
		return strconv.Itoa(i * input)
	}
}

func div(input int) fancyButton {
	return func(display string) string {
		i, err := strconv.Atoi(display)
		if err != nil {
			log.Fatalf("Failed to parse %s into int", display)
		}
		return strconv.Itoa(i / input)
	}
}

func replace(a, b string) fancyButton {
	return func(display string) string {
		return strings.ReplaceAll(display, a, b)
	}
}
