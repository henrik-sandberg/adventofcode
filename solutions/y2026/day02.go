package y2026

import (
	"cmp"
	"slices"

	"adventofcode/solutions/shared"
)

func Day02(input []string) (solution shared.Solution[int, int]) {
	waypoints := []byte("roygbv")
	program := []byte(input[0])
	distance := func(pr []byte) int {
		idx := 0
		res := 0
		for _, b := range pr {
			steps := slices.Index(waypoints, b) - idx
			if steps < 1 {
				steps += len(waypoints)
			}
			idx = (idx + steps) % len(waypoints)
			res += steps
		}
		return res
	}
	solution.Part1 = distance(program)

	slices.SortFunc(program, func(a, b byte) int {
		if a == 'r' {
			return -1
		}
		if b == 'r' {
			return 1
		}
		return -cmp.Compare(slices.Index(waypoints, a), slices.Index(waypoints, b))
	})
	solution.Part2 = distance(program)

	return
}
