package main

import (
	"slices"
	"testing"
)

func TestNumInstructions(t *testing.T) {
	testCases := map[string]int{
		"rgbrgbrgbr": 3,
		"?rv":        2,
		"o??v???y":   5,
		"??bg?v??":   4,
		"??b?????":   1,
		"???":        1,
		// // From input
		"r?rr?": 1,
		"g?b":   3,
	}

	for in, want := range testCases {
		t.Run(in, func(t *testing.T) {
			got := numInstructions(in)
			if got != want {
				t.Errorf("expecting %d got %d for %q", want, got, in)
			}
		})
	}
}

func TestCheckSeq(t *testing.T) {
	testCases := map[string]string{
		"rgbrgbrgbr": "rgb",
		"?rv":        "vr",
		"o??v???y":   "ovyvo",
		"??bg?v??":   "bvbg",
		"??b?????":   "b",
		"???":        "r", // Anything works here
		"r?rr?":      "r",
	}
	for in, seq := range testCases {
		t.Run(in, func(t *testing.T) {
			if !checkSeq(in, seq) {
				t.Fatalf("expecting %q to be the answer for %q", seq, in)
			}
		})
	}
}

func TestRecPermut(t *testing.T) {
	resp := []string{}
	recPermut(0, []rune("abcd"), &resp)
	slices.Sort(resp)
	t.Log(resp)
}

func TestCharRange(t *testing.T) {
	out := getCharPower(4, []rune{'a', 'b', 'c'})
	t.Log(out)
}

func TestGenerator(t *testing.T) {
	t.Log(generator(3, []rune{'a', 'b'}))
}
