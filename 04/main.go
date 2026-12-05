package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"strings"
)

//go:embed "input.txt"
var input string
var dict string = "roygbv"

type staticPos struct {
	c   rune
	idx int
}

func strLenCmp(a, b string) int {
	return len(a) - len(b)
}

func main() {
	input = strings.TrimSpace(input)
	lst := strings.Split(input, "\n")
	total := 0
	for i, l := range lst {
		t := numInstructions(l)
		if t == -1 {
			fmt.Println("cannot calculate for ", l)
			return
		}
		fmt.Printf("[%04d] %-8s: %d\n", i, l, t)
		total += t
	}

	fmt.Printf("Total: %d\n", total)
}

func numInstructions(in string) int {
	seqs := []string{}
	inDict := map[rune]struct{}{}

	first := 0
	last := 0
	for i := 0; i < len(in); i++ {
		seq := strings.Builder{}
		if in[i] == '?' {
			continue
		}

		if first == 0 {
			first = i
		}

		for ; i < len(in) && in[i] != '?'; i++ {
			inDict[rune(in[i])] = struct{}{}
			seq.WriteByte(in[i])
		}
		last = i

		seqs = append(seqs, seq.String())
	}

	// Simple cases:
	//  - No sequence
	if len(seqs) == 0 {
		return 1
	}

	if len(inDict) == 1 {
		return 1
	}

	//shortest sequence is 2 colours
	slices.SortStableFunc(seqs, strLenCmp)
	minSeqLen := len(inDict)
	maxSeqLen := first - last + 1
	if minSeqLen == 2 && maxSeqLen == 2 {
		return 2
	}

	// Perform an exhaustive-ish search
	fixElements := []staticPos{}
	for i, r := range in {
		if r != '?' {
			fixElements = append(fixElements, staticPos{r, i})
		}
	}
	maxLen := len(in)
	minLen := minSeqLen

	if minLen == maxLen {
		minLen = 1
	}

	// For some reason using a smaller inDict for the generator
	// makes it significantly slower o.O
	// Maybe it's something with the GC working more?
	// Anyway I'll keep the code commented out for whenever I came back
	//
	// inDictSlice := make([]rune, len(inDict))
	// for c := range inDict {
	// 	inDictSlice = append(inDictSlice, c)
	// }

	r := []string{}
	for i := minLen; i <= maxLen; i++ {
		r = append(r, generator(i, []rune(dict))...)
	}

	for _, l := range r {
		if checkSeq(in, l) {
			return len(l)
		}
	}

	return -1
}

func checkSeq(in, seq string) bool {
	lenIn := len(in)
	lenSeq := len(seq)

	factor := lenIn/lenSeq + 1
	generated := strings.Repeat(seq, factor)[:lenIn]

	for i, c := range in {
		if c == '?' {
			continue
		}
		if c != rune(generated[i]) {
			return false
		}
	}

	return true
}

func getCharPower(strLen int, charRange []rune) []int {
	charPowers := []int{}
	for x := range strLen {
		charPowers = append(charPowers, int(math.Pow(float64(len(charRange)), float64(strLen-x-1))))
	}

	return charPowers
}

// https://stackoverflow.com/a/73521378
func generator(strLen int, charRange []rune) []string {
	workbench := []rune{}
	results := [][]rune{}

	charPowers := getCharPower(strLen, charRange)
	for x := range strLen {
		for len(workbench) < int(math.Pow(float64(len(charRange)), float64(strLen))) {
			for _, char := range charRange {
				for range charPowers[x] {
					workbench = append(workbench, char)
				}
			}
		}
		results = append(results, workbench)
		workbench = []rune{}
	}

	f := []string{}
	for i := range len(results[0]) {
		b := strings.Builder{}
		for _, result := range results {
			b.WriteRune(result[i])
		}
		f = append(f, b.String())
	}

	return f
}
