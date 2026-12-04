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
type point struct {
	x, y int
}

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

func countTreesRotated(g grid) int {
	trees := 0
	size := len(g)

	for x := range size {
		for y := range size {
			for step := 1; step < size; step++ {
				a := point{x, y}
				for d := 1; d <= step; d++ {
					dx := step - d
					dy := d

					b := point{a.x + dx, a.y + dy}
					c := point{b.x - dy, b.y + dx}
					d := point{c.x - dx, c.y - dy}

					if !isValid(size, a, b, c, d) {
						continue
					}

					if g[a.x][a.y] == tree &&
						g[b.x][b.y] == tree &&
						g[c.x][c.y] == tree &&
						g[d.x][d.y] == tree {
						trees++
					}
				}
			}
		}
	}

	return trees
}

func isValid(size int, points ...point) bool {
	for _, p := range points {
		if p.x < 0 || p.y < 0 {
			return false
		}

		if p.x >= size || p.y >= size {
			return false
		}
	}

	return true
}

func main() {
	g, err := parseInput(input)
	if err != nil {
		log.Fatalf("cannot parse input: %s", err)
	}

	p1Squares := countTrees(g)
	p2Squares := countTreesRotated(g)

	fmt.Println("Part 1:", p1Squares)
	fmt.Println("Part 2:", p2Squares)
}
