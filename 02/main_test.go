package main

import "testing"

func TestCalcDistance(t *testing.T) {
	testCases := map[string]int{
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
		"obbvb":  16,
	}

	for p, want := range testCases {
		t.Run(p, func(t *testing.T) {
			got := calcDistance(p)
			if got != want {
				t.Errorf("Expecting distance of %d for %q, got %d instead", want, p, got)
			}
		})
	}
}

func TestSortProgram(t *testing.T) {
	testCases := map[string]string{
		"rybryb": "rrbbyy",
		"vrvbvg": "rvvvbg",
	}

	for p, want := range testCases {
		t.Run(p, func(t *testing.T) {
			got := sortProgram(p)
			if got != want {
				t.Errorf("expecting %q for program %q, got %q instead", want, p, got)
			}
		})
	}
}
