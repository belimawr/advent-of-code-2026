package main

import (
	_ "embed"
	"errors"
	"fmt"
	"iter"
	"log"
	"math"
	"strconv"
	"strings"
	"unicode"
)

//go:embed "input.txt"
var in string

var ex string = "[9] [*9] [/2] [1->9] [oct] [bksp]"

type operation interface {
	operate(string) string
}

type opType int

const (
	opAppend opType = iota
	opMult
	opDivide
	opReplace
	opOct
	opBksp
)

type op struct {
	typ  opType
	a, b int
}

func (o op) String() string {
	switch o.typ {
	case opAppend:
		return fmt.Sprintf("[%d]", o.a)
	case opMult:
		return fmt.Sprintf("[*%d]", o.a)
	case opDivide:
		return fmt.Sprintf("[/%d]", o.a)
	case opReplace:
		return fmt.Sprintf("[%d->%d]", o.a, o.b)
	case opOct:
		return "[oct]"
	case opBksp:
		return "[bksp]"
	default:
		return "[Invalid Operation]"
	}
}

func (o op) operate(in string) string {
	inN, err := strconv.Atoi(in)
	if err != nil {
		return err.Error()
	}

	switch o.typ {
	case opAppend:
		if in == "0" {
			in = ""
		}
		return fmt.Sprintf("%s%d", in, o.a)
	case opMult:
		return fmt.Sprintf("%d", inN*o.a)
	case opDivide:
		return fmt.Sprintf("%d", inN/o.a)
	case opReplace:
		aStr := fmt.Sprint(o.a)
		bStr := fmt.Sprint(o.b)
		return strings.ReplaceAll(in, aStr, bStr)
	case opOct:
		return fmt.Sprintf("%o", inN)
	case opBksp:
		if len(in) == 1 {
			return "0"
		}
		return in[:len(in)-1]
	default:
		return "[Invalid Operation]"
	}
}

func parseOp(strOp string) (operation, error) {
	if len(strOp) < 3 {
		return nil, fmt.Errorf("Invalid input format: %q", strOp)
	}

	first := strOp[0]
	last := strOp[len(strOp)-1]
	if first != '[' || last != ']' {
		return nil, fmt.Errorf("Operation must start with '[' and end with '] got: %q", strOp)
	}

	strOp = strOp[1 : len(strOp)-1]

	// [oct] and [bksp]
	switch strOp {
	case "oct":
		return op{typ: opOct}, nil
	case "bksp":
		return op{typ: opBksp}, nil
	}

	// [A->B]
	split := strings.Split(strOp, "->")
	if len(split) == 2 {
		// Validate the numbers
		a, err := strconv.Atoi(split[0])
		if err != nil {
			return nil, fmt.Errorf("cannot parse %q: %s", strOp, err)
		}
		b, err := strconv.Atoi(split[1])
		if err != nil {
			return nil, fmt.Errorf("cannot parse %q: %s", strOp, err)
		}
		return op{typ: opReplace, a: a, b: b}, nil
	}

	// [A]
	if unicode.IsDigit(rune(strOp[0])) {
		n, err := strconv.Atoi(strOp)
		if err != nil {
			return nil, fmt.Errorf("cannot parse %q as interger: %w", strOp, err)
		}
		return op{typ: opAppend, a: n}, nil
	}

	// [*A] and [/A]
	operand := strOp[0]
	nStr := strOp[1:]
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return nil, fmt.Errorf("cannot parse operation %q: %w", strOp, err)
	}

	switch operand {
	case '/':
		if n == 0 {
			return nil, errors.New("cannot divide by zero")
		}
		return op{typ: opDivide, a: n}, nil
	case '*':
		return op{typ: opMult, a: n}, nil
	}

	return nil, fmt.Errorf("cannot parse %q", strOp)
}

func parseInput(in string) ([]operation, error) {
	in = strings.TrimSpace(in)
	lst := strings.Split(in, " ")
	if len(lst) == 0 {
		return nil, nil
	}

	ops := make([]operation, 0, len(lst))
	for i, el := range lst {
		o, err := parseOp(el)
		if err != nil {
			return nil, fmt.Errorf("cannot parse operation %d: %w", i, err)
		}

		ops = append(ops, o)
	}

	return ops, nil
}

func calc(ops []operation, in string) int {
	for _, o := range ops {
		in = o.operate(in)
	}

	ret, err := strconv.Atoi(in)
	if err != nil {
		return -1
	}

	return ret
}

func canBeFirst(o operation) bool {
	return o.operate("0") != "0"
}

func powerSlice(lstLen int, dictLen int) []int {
	charPowers := []int{}
	for x := range lstLen {
		charPowers = append(charPowers, int(math.Pow(float64(dictLen), float64(lstLen-x-1))))
	}

	return charPowers
}

func colIter[T any](rep, total int, lst []T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for {
			i := 0
			for i < total {
				for _, el := range lst {
					for range rep {
						i++
						if !yield(el) {
							return
						}
					}
				}
			}
		}
	}
}

func myIter(strLen int, lst []operation) iter.Seq[[]operation] {
	used := map[string]struct{}{}
	return func(yield func([]operation) bool) {
		dictLen := len(lst)
		colSize := int(math.Pow(float64(dictLen), float64(strLen)))

		iters := []func() (operation, bool){}
		stops := []func(){}

		for _, p := range powerSlice(strLen, len(lst)) {
			i, stop := iter.Pull(colIter(p, colSize, lst))
			iters = append(iters, i)
			stops = append(stops, stop)
		}

		// for range dictLen {
		for range colSize {
			tmp := []operation{}
			for i, it := range iters {
				o, ok := it()
				if !ok {
					log.Fatalf("Iterator %d stopped", i)
				}

				if i == 0 || len(tmp) == 0 {
					if !canBeFirst(o) {
						continue
					}
				}

				tmp = append(tmp, o)
			}

			str := fmt.Sprint(tmp)
			_, exists := used[str]

			if len(tmp) == 0 || exists {
				continue
			}

			used[str] = struct{}{}

			if !yield(tmp) {
				log.Fatal("yield returned false")
			}
		}
	}
}

func main() {
	lst, err := parseInput(in)
	if err != nil {
		log.Fatalf("cannot parse input %q: %s", in, err)
	}

	set := map[int]struct{}{}
	for l := range myIter(3, lst) {
		n := calc(l, "0")
		set[n] = struct{}{}
		if n == 0 {
			continue
		}
	}

	total := 0
	for n := range set {
		total += n
	}

	fmt.Println("The total is:", total)
}
