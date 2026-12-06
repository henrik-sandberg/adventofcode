package y2023

import (
	"adventofcode/solutions/shared"
)

func Day17(input []string) (solution shared.Solution[int, int]) {
	grid := shared.NewGrid(input)
	target := complex(float64(len(input[0])-1), float64(len(input)-1))
	solver := func(minSteps, maxSteps int) int {
		type pathkey struct {
			position  complex128
			direction complex128
		}
		seen := make(map[pathkey]bool)
		var pq shared.PriorityQueue[pathkey]
		pq.Push(pathkey{0, 1}, 0)
		pq.Push(pathkey{0, 1i}, 0)
		for pq.Len() > 0 {
			key, cost, _ := pq.Pop()
			if key.position == target {
				return cost
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			for _, turn := range []complex128{1i, -1i} {
				dir := key.direction * turn
				for k := minSteps; k <= maxSteps; k++ {
					next := key.position + dir*complex(float64(k), 0)
					if _, ok := grid[next]; !ok {
						break
					}
					c := cost
					for step := 1; step <= k; step++ {
						c += int(grid[key.position+dir*complex(float64(step), 0)] - '0')
					}
					pq.Push(pathkey{next, dir}, c)
				}
			}
		}
		panic("Did not reach target")
	}
	solution.Part1 = solver(1, 3)
	solution.Part2 = solver(4, 10)
	return
}
