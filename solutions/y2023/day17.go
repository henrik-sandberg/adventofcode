package y2023

import (
	"adventofcode/solutions/shared"
)

func Day17(input []string) (solution shared.Solution[int, int]) {
	grid := shared.NewGrid(input)
	target := complex(float64(len(input[0])-1), float64(len(input)-1))
	solver := func(minSteps, maxSteps int) int {
		type position struct {
			tile      complex128
			direction complex128
		}
		var pq shared.PriorityQueue[position]
		pq.Push(position{tile: 0, direction: 1}, 0)
		pq.Push(position{tile: 0, direction: 1i}, 0)
		seen := map[position]bool{}
		for pq.Len() > 0 {
			pos, cost, _ := pq.Pop()
			if pos.tile == target {
				return cost
			}
			if seen[pos] {
				continue
			}
			seen[pos] = true
			for _, turn := range []complex128{1i, -1i} {
				dir := pos.direction * turn
				for k := minSteps; k <= maxSteps; k++ {
					next := pos.tile + dir*complex(float64(k), 0)
					if _, ok := grid[next]; !ok {
						break
					}
					c := cost
					for step := 1; step <= k; step++ {
						c += int(grid[pos.tile+dir*complex(float64(step), 0)] - '0')
					}
					pq.Push(position{next, dir}, c)
				}
			}
		}
		panic("Did not reach target")
	}
	solution.Part1 = solver(1, 3)
	solution.Part2 = solver(4, 10)
	return
}
