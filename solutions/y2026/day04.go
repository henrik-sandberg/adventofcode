package y2026

import (
	"strings"

	"adventofcode/solutions/shared"
)

func Day04(input []string) (solution shared.Solution[int, int]) {
	solve := func(s string) int {
	next:
		for i := 1; i < len(s); i++ {
			for j := range i {
				var seen byte
				for k := j; k < len(s); k += i {
					if s[k] == '?' {
						continue
					}
					if seen != 0 && seen != s[k] {
						continue next
					}
					seen = s[k]
				}
			}
			return i
		}
		return len(s)
	}
	for _, s := range input {
		solution.Part1 += solve(s)
	}
	solution.Part2 = solve(strings.Join(input, ""))
	return
}
