package y2026

import (
	"adventofcode/solutions/shared"
	"math"
	"strconv"
	"strings"
)

func Day08(input []string) (solution shared.Solution[string, string]) {
	seed, _ := strings.CutPrefix(input[0], "Seed: ")
	passwordStart, _ := strings.CutPrefix(input[1], "Password start: ")
	passwordLength, _ := strings.CutPrefix(input[2], "Password length: ")
	start, _ := strconv.Atoi(passwordStart)
	length, _ := strconv.Atoi(passwordLength)

	previousIndex := func(idx int) int {
		q := idx + 1 - len(seed)
		s := int(math.Ceil(math.Sqrt(float64(2*q)+0.25) - 0.5))
		r := q - s*(s-1)/2
		return 2*s - 1 - r
	}

	solve := func(start, length int) string {
		var builder strings.Builder
		builder.Grow(len(seed))
		for n := range length {
			idx := start + n - 1
			for idx >= len(seed) {
				idx = previousIndex(idx)
			}
			builder.WriteByte(seed[idx])
		}
		return builder.String()
	}
	solution.Part1 = solve(start, length)
	solution.Part2 = solve(start+1e14, length)
	return
}
