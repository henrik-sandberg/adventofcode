package y2026

import (
	"math"
	"strconv"
	"strings"

	"adventofcode/solutions/shared"
)

func Day08(input []string) (solution shared.Solution[string, string]) {
	seed := strings.TrimPrefix(input[0], "Seed: ")
	start, _ := strconv.Atoi(strings.TrimPrefix(input[1], "Password start: "))
	length, _ := strconv.Atoi(strings.TrimPrefix(input[2], "Password length: "))

	previousIndex := func(idx int) int {
		q := idx + 1 - len(seed)
		s := int(math.Ceil(math.Sqrt(float64(2*q)+0.25) - 0.5))
		r := q - s*(s-1)/2
		return 2*s - 1 - r
	}

	solve := func(start, length int) string {
		var builder strings.Builder
		builder.Grow(length)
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
