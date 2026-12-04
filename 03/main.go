package main

import (
	_ "embed"
	"fmt"
	"log"
	"strings"
)

//go:embed "input.txt"
var input string

type tile bool
type grid [][]tile

var tree tile = true
var ground tile = false

func (t tile) String() string {
	if t == tree {
		return "#"
	}
	return "."
}

func (g grid) String() string {
	b := strings.Builder{}
	b.WriteString("\n")
	for _, l := range g {
		for _, el := range l {
			b.WriteString(el.String())
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	return b.String()
}

func parseInput(in string) (grid, error) {
	in = strings.TrimSpace(in)
	lines := strings.Split(in, "\n")
	size := len(lines)

	m := make([][]tile, size)

	for i, l := range lines {
		if len(l) != size {
			return nil, fmt.Errorf(
				"input is not a square, line %d is %d long instead of %d",
				i, len(l), size,
			)
		}
		m[i] = make([]tile, size)

		for j, el := range l {
			switch el {
			case '.':
				m[i][j] = ground
			case '#':
				m[i][j] = tree
			default:
				return nil, fmt.Errorf(
					"invalid input character %q at [%d,%d]",
					el, i, j,
				)
			}
		}
	}

	return m, nil
}

func countTrees(g grid) int {
	trees := 0
	size := len(g)

	for x := range size {
		for y := range size {
			for step := 1; step < size; step++ {
				if x+step >= size || y+step >= size {
					continue
				}

				if g[x][y] == tree &&
					g[x][y+step] == tree &&
					g[x+step][y] == tree &&
					g[x+step][y+step] == tree {
					trees++
				}
			}
		}
	}

	return trees
}

func main() {
	g, err := parseInput(input)
	if err != nil {
		log.Fatalf("cannot parse input: %s", err)
	}

	squares := countTrees(g)
	fmt.Println(squares)
}
