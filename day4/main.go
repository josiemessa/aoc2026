package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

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
	var (
		res1    int
		bigLine strings.Builder
	)
	for _, in := range lines {
		bigLine.WriteString(in)
		res1 += part1(in)
	}
	//fmt.Println("Part 1:", res1)
	now := time.Now()
	fmt.Println("Part 2:", part1(bigLine.String()))
	fmt.Printf("in %d ms\n", time.Since(now).Milliseconds())
}

func part1(in string) int {
	// substring has to be at minimum all unique characters in the string
	unique := make(map[int32]bool)
	for _, c := range in {
		if c == '?' {
			continue
		}
		unique[c] = true
	}

	// if only no or 1 character appears in the whole string then we're done
	if len(unique) <= 1 {
		return 1
	}
	subStr := make([]uint8, len(unique))
	for i := range subStr {
		if in[i] == '?' {
			continue
		}
		subStr[i] = in[i]
	}
	for !testSubstring(in, subStr) {
		subStr = make([]uint8, len(subStr)+1)
		for i := range subStr {
			if in[i] == '?' {
				continue
			}
			subStr[i] = in[i]
		}
	}
	tostring := func(substr []uint8) string {
		var s strings.Builder
		for _, u := range substr {
			if u == 0 {
				u = '?'
			}
			s.Write([]byte(string(u)))
		}
		return s.String()
	}

	log.Printf("%s:   %d (%s)\n", in, len(subStr), tostring(subStr))
	return len(subStr)

}

func testSubstring(str string, subStr []uint8) bool {
	for i, u := range subStr {
		for j := len(subStr) + i; j < len(str); j += len(subStr) {
			if str[j] == '?' {
				continue
			}
			if u == 0 {
				subStr[i], u = str[j], str[j]
				continue
			}
			if str[j] != u {
				return false
			}
		}
	}
	return true
}

func part1Old(in string) int {
	// need to find the shortest unique repeating substring.
	var (
		substr []uint8
	)
	// find the first non ? character and make that our starting substr
	for i := range in {
		r := in[i]
		if r == '?' {
			continue
		}
		substr = []uint8{r}
		break
	}
	if len(substr) == 0 {
		return 1
	}

	for i := 0; i < len(in); {
		sliceEnd := min(i+len(substr), len(in)-1)
		if equivalent(in[i:sliceEnd], substr) {
			i += len(substr)
			continue
		}
		// need to increase the size of our substr
		// we need to take the currently non matching character and add it onto the end of the last matching pattern
		if i > len(substr) {
			// grim
			fmt.Println("bad timeline")
		} else {
			// we can just take the next character
			substr = append(substr, in[len(substr)])
			i = 0
		}
	}
	return len(substr)
}

func equivalent(a string, b []uint8) bool {
	for i := 0; i < len(b); i++ {
		if i >= len(a) {
			return true
		}
		if a[i] != b[i] && a[i] != '?' && b[i] != 0 {
			return false
		}
	}
	return true
}
