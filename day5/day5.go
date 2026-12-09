package day5

import (
	"strconv"
	"strings"
)

const combinations = 3

type instructionType int

const (
	SINGLE instructionType = iota
	PERMUTATION
	CONVERSION
	ARITHMETIC
)

type comb struct {
	t    instructionType
	ins  string
	from int
	to   int
}

func ExB(lines []string) (int, error) {
	buttons := make([]comb, 0)
	for i := range strings.FieldsSeq(lines[0]) {
		buttons = append(buttons, parse(i))
	}

	seen := map[int]bool{}
	exploreB(0, buttons, seen)

	sum := 0
	for v := range seen {
		sum += v
	}

	return sum, nil
}

func ExA(lines []string) (int, error) {
	buttons := make([]comb, 0)
	for i := range strings.FieldsSeq(lines[0]) {
		buttons = append(buttons, parse(i))
	}

	seen := map[int]bool{}
	explore(0, 0, buttons, seen)

	sum := 0
	for v := range seen {
		sum += v
	}

	return sum, nil
}

func parse(s string) comb {
	ins := strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")

	switch {
	case ins == "oct" || ins == "bksp":
		return comb{t: PERMUTATION, ins: ins}
	case strings.Contains(ins, "->"):
		parts := strings.Split(ins, "->")
		from, _ := strconv.Atoi(parts[0])
		to, _ := strconv.Atoi(parts[1])
		return comb{t: CONVERSION, ins: ins, from: from, to: to}
	case strings.HasPrefix(ins, "*") || strings.HasPrefix(ins, "/"):
		return comb{t: ARITHMETIC, ins: ins}
	default:
		return comb{t: SINGLE, ins: ins}
	}
}

func exploreB(v int, buttons []comb, seen map[int]bool) {
	if seen[v] {
		return
	}
	seen[v] = true

	for _, b := range buttons {
		n := apply(b, v)
		if n > 9999 {
			continue
		}
		exploreB(n, buttons, seen)
	}
}

func explore(v, depth int, buttons []comb, seen map[int]bool) {
	seen[v] = true
	if depth == combinations {
		return
	}
	for _, b := range buttons {
		explore(apply(b, v), depth+1, buttons, seen)
	}
}

func apply(b comb, v int) int {
	switch b.t {
	case SINGLE:
		if v == 0 {
			n, _ := strconv.Atoi(b.ins)
			return n
		}
		n, _ := strconv.Atoi(strconv.Itoa(v) + b.ins)
		return n

	case ARITHMETIC:
		n, _ := strconv.Atoi(b.ins[1:])
		if b.ins[0] == '*' {
			return v * n
		}
		return v / n

	case CONVERSION:
		s := strings.ReplaceAll(strconv.Itoa(v), strconv.Itoa(b.from), strconv.Itoa(b.to))
		n, _ := strconv.Atoi(s)
		return n

	case PERMUTATION:
		if b.ins == "oct" {
			return convertToOct(v)
		}
		return v / 10
	}
	return v
}

func convertToOct(value int) int {
	res, place := 0, 1
	for ; value > 0; value /= 8 {
		res += (value % 8) * place
		place *= 10
	}
	return res
}
