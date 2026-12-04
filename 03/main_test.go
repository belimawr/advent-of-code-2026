package main

import (
	"strings"
	"testing"
)

func TestParseInput(t *testing.T) {
	expected := grid{
		[]tile{tree, ground, ground, tree},
		[]tile{ground, tree, tree, ground},
		[]tile{ground, tree, tree, ground},
		[]tile{tree, ground, ground, tree},
	}
	in := `
#..#
.##.
.##.
#..#`

	m, err := parseInput(in)
	if err != nil {
		t.Fatal(err)
	}

	// It's a test, let it panic if the size is wrong
	for i, l := range expected {
		for j, el := range l {
			if m[i][j] != el {
				t.Fatalf("expecting [%d][%d] = %q got %q instead", i, j, el, m[i][j])
			}
		}
	}
}

var examples = map[string]int{
	`#...#
.....
.....
.....
#...#`: 1,

	`.....
.....
.##..
.##..
.....`: 1,

	`#.###
.##.#
##.##
.#.#.
.##.#`: 1,

	`#..#
.##.
.##.
#..#`: 2,

	`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`: 2,

	`#.#.#
.....
#.#.#
.....
#.#.#`: 5,

	`#####
#####
#####
#####
#####`: 30,
}

func TestCountTrees(t *testing.T) {
	for in, want := range examples {
		name := strings.ReplaceAll(in, "\n", "-")
		t.Run(name, func(t *testing.T) {
			g, err := parseInput(in)
			if err != nil {
				t.Fatal(err)
			}
			got := countTrees(g)

			if got != want {
				t.Fatalf("expecting %d got %d", want, got)
			}
		})
	}
}

var examplesRotated = map[string]int{
	`#...#
.....
.....
.....
#...#`: 1,
	`.#...
....#
.....
#....
...#.`: 1,

	`..#..
.....
#...#
.....
..#..`: 1,

	`....#..
.......
#......
.......
......#
.......
..#....`: 1,

	`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`: 6,

	`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`: 6,

	`#.###
.##.#
##.##
.#.#.
.##.#`: 5,

	`#######
#######
#######
#######
#######
#######
#######`: 196,
}

func TestCountTreesRotated(t *testing.T) {
	for in, want := range examplesRotated {
		name := strings.ReplaceAll(in, "\n", "-")
		t.Run(name, func(t *testing.T) {
			g, err := parseInput(in)
			if err != nil {
				t.Fatal(err)
			}
			got := countTreesRotated(g)

			if got != want {
				t.Fatalf("expecting %d got %d", want, got)
			}
		})
	}
}
