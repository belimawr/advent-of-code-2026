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

func strLenCmp(a, b string) int {
	return len(a) - len(b)
}

func main() {
	input = strings.TrimSpace(input)
	lst := strings.Split(input, "\n")
	total := 0
	for i, l := range lst {
		fmt.Println(i, l)
		t := numInstructions(l)
		if t == -1 {
			fmt.Println("cannot calculate for ", l)
			return
		}

		total += t
	}

	fmt.Println("\n", total)
}

func numInstructions(in string) int {
	seqs := []string{}
	for i := 0; i < len(in); i++ {
		seq := strings.Builder{}
		c := in[i]
		if c == '?' {
			continue
		}

		for ; i < len(in) && in[i] != '?'; i++ {
			seq.WriteByte(in[i])
		}

		seqs = append(seqs, seq.String())
	}

	// Simple cases:
	//  - No sequence
	//  - Shortest sequence is 1 colour
	//  - Shortest sequence is 2 colours
	if len(seqs) == 0 {
		return 1
	}

	if len(seqs) == 1 && len(seqs[0]) == 1 {
		return 1
	}

	//shortest sequence is 2 colours
	slices.SortStableFunc(seqs, strLenCmp)
	minSeqLen := len(seqs[0])
	maxSeqLen := len(seqs[len(seqs)-1])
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

	r := []string{}
	for i := minLen; i <= maxLen; i++ {
		r = append(r, generator(i, []rune(dict))...)
	}

	// fmt.Println(r)
	for _, l := range r {
		// fmt.Println("checkSeq", in, l)
		if checkSeq(in, l) {
			return len(l)
		}
	}

	return -1
}

var dict string = "roygbv"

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

func recPermut(i int, s []rune, resp *[]string) {
	if i == len(s) {
		*resp = append(*resp, string(s))
		return
	}

	for j := i; j < len(s); j++ {
		s[i], s[j] = s[j], s[i]
		recPermut(i+1, s, resp)
		s[i], s[j] = s[j], s[i]
	}
}

type staticPos struct {
	c   rune
	idx int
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
