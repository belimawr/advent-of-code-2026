package main

import (
	_ "embed"
	"fmt"
	"iter"
	"slices"
	"strings"
)

//go:embed input.txt
var program string

func waypoints() iter.Seq[string] {
	src := "roygbv"
	p := 0
	return func(yield func(string) bool) {
		for {
			v := string(src[p%6])
			if !yield(v) {
				return
			}
			p++
		}
	}
}

func main() {
	program = strings.TrimSpace(program)
	fmt.Println("Program length:", len(program))

	dist1 := calcDistance(program)
	fmt.Println("Part 1 distance:", dist1)

	program2 := sortProgram(program)
	dist2 := calcDistance(program2)
	fmt.Println("Part 2 distance:", dist2)
}

func sortProgram(program string) string {
	rprogram := []rune(program)
	slices.SortFunc(rprogram, func(a, b rune) int {
		vals := map[rune]int{
			'r': 6,
			'o': 1,
			'y': 2,
			'g': 3,
			'b': 4,
			'v': 5,
		}
		return vals[b] - vals[a]
	})
	return string(rprogram)
}

func calcDistance(program string) int {
	next, cancel := iter.Pull(waypoints())
	defer cancel()
	next()

	dist := 0
	for _, pr := range program {
		p := string(pr)
		for {
			v, ok := next()
			if !ok {
				break
			}
			dist++
			if v == p {
				break
			}
		}
	}

	return dist
}
