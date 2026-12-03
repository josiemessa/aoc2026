package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_part1(t *testing.T) {
	testcases := []struct {
		in   string
		want int
	}{
		{
			in: `
#...#
.....
.....
.....
#...#
`,
			want: 1,
		},
		{
			in: `
.#..#
.....
.....
.#..#
.....`,
			want: 1,
		},
		{
			in: `
.....
.....
.##..
.##..
.....
`,
			want: 1,
		},
		{
			in: `
#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 1,
		},
		{
			in: `
#..#
.##.
.##.
#..#`,
			want: 2,
		},
		{
			in: `
#...#
.....
..#.#
.....
#.#.#`,
			want: 2,
		},
		{
			in: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			want: 2,
		},
		{
			in: `
.##..
.##.#
.....
#.##.
..##.
`,
			want: 2,
		},
		{
			in: `
#.#.#
.....
#.#.#
.....
#.#.#`,
			want: 5,
		},
		{
			in: `
#####
#####
#####
#####
#####`,
			want: 30,
		},
	}

	for i, testcase := range testcases {
		t.Run(fmt.Sprintf("Testcase %d: %d", i, testcase.want), func(t *testing.T) {
			lines := strings.Split(strings.TrimSpace(testcase.in), "\n")
			grid = makeGrid(lines)
			require.Equal(t, part1(), testcase.want)
		})
	}
}

func Test_part2(t *testing.T) {
	testcases := []struct {
		in   string
		want int
	}{
		{
			in: `
#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			in: `
.#...
....#
.....
#....
...#.
`,
			want: 1,
		},
		{
			in: `
..#..
.....
#...#
.....
..#..
`,
			want: 1,
		},
		{
			in: `
....#..
.......
#......
.......
......#
.......
..#....
`,
			want: 1,
		},
		{
			in: `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			want: 6,
		},
		{
			in: `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`,
			want: 6,
		},
		{
			in: `
#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 5,
		},
		{
			in: `
#######
#######
#######
#######
#######
#######
#######
`,
			want: 196,
		},
	}
	for i, testcase := range testcases {
		t.Run(fmt.Sprintf("Testcase %d: %d", i, testcase.want), func(t *testing.T) {
			lines := strings.Split(strings.TrimSpace(testcase.in), "\n")
			grid = makeGrid(lines)
			require.Equal(t, part2(), testcase.want)
		})
	}
}
