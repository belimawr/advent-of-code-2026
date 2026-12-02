package main

import (
	_ "embed"
	"fmt"
	"iter"
	"slices"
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
	program = program[:len(program)-1]
	fmt.Println("Program length:", len(program))
	next, cancel := iter.Pull(waypoints())
	defer cancel()
	next()

	// program = "roygbv" // 11
	// program = "vbgyor" // 30
	// program = "vvvvvv" // 35
	// program = "obbvb"  // 16
	// Part 2
	// program = "rybryb"             // rrbbyy -> 32
	// program = "vrvbvg"             // rvvvbg -> 33
	// program = "groovyyoyo"         // 55
	// program = "roygbvroygbvroygbv" // 103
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
	program = string(rprogram)
	steps := 0
	for _, pr := range program {
		p := string(pr)
		for {
			v, ok := next()
			if !ok {
				break
			}
			steps++
			if v == p {
				break
			}
		}
	}

	fmt.Println("Total steps:", steps)
}
