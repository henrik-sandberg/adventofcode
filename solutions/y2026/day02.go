package y2026

import (
	"slices"

	"adventofcode/solutions/shared"
)

func Day02(input []string) (solution shared.Solution[int, int]) {
	waypoints := []byte("roygbv")
	program := []byte(input[0])
	idx := 0
	lastStop := len(waypoints)
	for _, p := range program {
		target := slices.Index(waypoints, p)
		steps := target - idx
		if steps < 1 {
			steps += len(waypoints)
		}
		solution.Part1 += steps
		idx = target
		if target > 0 {
			lastStop = min(lastStop, target)
		}
	}
	solution.Part2 = len(waypoints)*(len(program)-1) + lastStop
	return
}
