package y2026

import (
	"adventofcode/solutions/shared"
)

func Day03(input []string) (solution shared.Solution[int, int]) {
	grid := shared.NewGrid(input)
	trees := grid.FindAll('#')
	for _, a := range trees {
		for _, b := range trees {
			d := b - a
			if real(d) <= 0 || imag(d) < 0 {
				continue
			}
			if grid[a+d*1i] == '#' && grid[b+d*1i] == '#' {
				solution.Part2++
				if imag(d) == 0 {
					solution.Part1++
				}
			}
		}
	}
	return
}
