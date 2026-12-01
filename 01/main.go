package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type item struct {
	k, v int
}

func cmpItem(a, b item) int {
	// return the reverse because we want the highest first
	return b.v - a.v
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatalf("cannot read 'input.txt': %s", err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)

	nums := map[int]int{}
	i := 0
	for sc.Scan() {
		line := sc.Text()
		n, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("cannot read line %d: %s", i, err)
		}

		nums[n]++
		i++
	}

	if sc.Err() != nil {
		log.Fatalf("could not read the whole file: %s", err)
	}

	set := []item{}
	for k, v := range nums {
		set = append(set, item{k: k, v: v})
	}

	slices.SortStableFunc(set, cmpItem)

	if len(set) < 3 {
		log.Fatalf("unique input numbers are %d, expecting 3", len(set))
	}

	fmt.Println("Total number of IDs:", len(set))
	fmt.Println("Total number of crates:", i)
	fmt.Println("\nMost common IDs:")
	for i := range 3 {
		fmt.Println("ID: ", set[i].k, " Occurrences: ", set[i].v)
	}

	fmt.Printf("Most Common IDs multiplied: %d\n", set[0].k*set[1].k*set[2].k)

	fmt.Println("\nLeast common IDs:")
	l := len(set) - 1
	for i := range 3 {
		fmt.Println("ID: ", set[l-i].k, "Occurrences:", set[l-i].v)
	}

	fmt.Printf("Least Common IDs multiplied: %d\n", set[l-0].k*set[l-1].k*set[l-2].k)
}
