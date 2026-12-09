package main

import (
	"fmt"
	"testing"
)

func TestOperations(t *testing.T) {
	testCases := map[string]struct {
		button  string
		in      string
		want    string
		wantErr bool
	}{
		"[9]": {
			button: "[9]",
			in:     "0",
			want:   "9",
		},
		"[*9]": {
			button: "[*9]",
			in:     "9",
			want:   "81",
		},
		"[/2]": {
			button: "[/2]",
			in:     "84",
			want:   "42",
		},
		"[/0]": {
			button:  "[/0]",
			wantErr: true,
		},
		"[1->9]": {
			button: "[1->9]",
			in:     "1231",
			want:   "9239",
		},
		"[oct]": {
			button: "[oct]",
			in:     "123",
			want:   "173",
		},
		"[bksp] - 26": {
			button: "[bksp]",
			in:     "26",
			want:   "2",
		},
		"[bksp] - 2": {
			button: "[bksp]",
			in:     "2",
			want:   "0",
		},
		"[bksp] - 0": {
			button: "[bksp]",
			in:     "0",
			want:   "0",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			o, err := parseOp(tc.button)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expecting an error")
				}
				return
			}

			if err != nil {
				t.Fatalf("did not expect an error parsing operation: %s", err)
			}

			got := o.operate(tc.in)
			if got != tc.want {
				t.Errorf("expecting %q got %q", tc.want, got)
			}
		})
	}
}

func TestParseInput(t *testing.T) {
	expected := []op{
		{typ: opAppend, a: 9},
		{typ: opMult, a: 9},
		{typ: opDivide, a: 2},
		{typ: opReplace, a: 1, b: 9},
		{typ: opOct},
		{typ: opBksp},
	}

	ops, err := parseInput(ex)
	if err != nil {
		t.Fatalf("did not expect an error parsing input: %s", err)
	}

	for i, want := range expected {
		if ops[i] != want {
			t.Errorf("[%d] expecting %q, got %q", i, want, ops[i])
		}
	}
}

func TestCalc(t *testing.T) {
	// 121: [9][*9][oct]
	want := 121
	lst := []operation{
		op{typ: opAppend, a: 9},
		op{typ: opMult, a: 9},
		op{typ: opOct},
	}

	got := calc(lst, "0")
	if got != 121 {
		t.Fatalf("expecting %d got %d", want, got)
	}
}

func TestIntegration(t *testing.T) {
	testCases := map[string]int{
		"[9] [oct]":       11,
		"[9] [*9] [1->9]": 89,
		"[9] [*9] [bksp]": 8,
	}

	for k, want := range testCases {
		t.Run(k, func(t *testing.T) {
			ops, err := parseInput(k)
			if err != nil {
				t.Fatalf("did not expect an error calling parseInput: %s", err)
			}

			got := calc(ops, "0")
			if got != want {
				t.Fatalf("expecting %d got %d", want, got)
			}
		})
	}
}

func TestCanBeFirst(t *testing.T) {
	testCases := map[bool][]op{
		true: {
			{typ: opAppend, a: 9},
			{typ: opReplace, a: 0, b: 9},
		},
		false: {
			{typ: opReplace, a: 1, b: 9},
			{typ: opOct},
			{typ: opBksp},
			{typ: opMult, a: 9},
			{typ: opDivide, a: 2},
		},
	}

	for tc, cases := range testCases {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			for _, o := range cases {
				got := canBeFirst(o)
				if got != tc {
					t.Errorf("expecting %t for %s, got %t", tc, o, got)
				}
			}
		})
	}
}
