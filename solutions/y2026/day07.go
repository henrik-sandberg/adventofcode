package y2026

import (
	"fmt"
	"strconv"
	"strings"

	"adventofcode/solutions/shared"
)

func Day07(input []string) (solution shared.Solution[string, string]) {
	resolvers := make(map[string]func() complex128)
	parseLazyResolver := func(s string) (string, func() complex128) {
		fs := strings.Fields(s)
		id := fs[0]
		parseComplex := func(s string) complex128 {
			x, y, _ := strings.Cut(s, ",")
			xf, _ := strconv.ParseFloat(x, 64)
			yf, _ := strconv.ParseFloat(y, 64)
			return complex(xf, yf)
		}
		return id, func() complex128 {
			if fs[2] == "at" {
				return parseComplex(fs[3])
			}
			if fs[3] == "from" {
				target := fs[4]
				offset := parseComplex(fs[2])
				return resolvers[target]() + offset
			}
			if fs[2] == "between" {
				a := resolvers[fs[3]]()
				b := resolvers[fs[5]]()
				return (a + b) / 2
			}
			panic("unknown op " + s)
		}
	}
	for _, s := range input {
		id, f := parseLazyResolver(s)
		resolvers[id] = f
	}

	p1 := resolvers["SHOVEL"]()
	solution.Part1 = fmt.Sprintf("%d,%d", int(real(p1)), int(imag(p1)))
	return
}
