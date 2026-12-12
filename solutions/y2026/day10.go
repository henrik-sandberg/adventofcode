package y2026

import (
	"encoding/binary"
	"math"
	"slices"

	"adventofcode/solutions/shared"
)

func Day10(input []string) (solution shared.Solution[int, int]) {
	dirs := []complex128{1, 1i, -1, -1i}
	var grids []shared.Grid
	input = append(input, "")
	for len(input) > 0 {
		endIdx := slices.Index(input, "")
		grids = append(grids, shared.NewGrid(input[:endIdx]))
		input = input[endIdx+1:]
	}
	floodFill := func(g shared.Grid) map[complex128]int {
		seen := make(map[complex128]int)
		for _, start := range g.FindAll('S') {
			seen[start] = 0
			queue := []complex128{start}
			for len(queue) > 0 {
				current := queue[0]
				queue = queue[1:]
				steps := seen[current]
				for _, dir := range dirs {
					next := current + dir
					if g[next] == '#' {
						continue
					}
					if d, ok := seen[next]; !ok || steps+1 < d {
						seen[next] = steps + 1
						queue = append(queue, next)
					}
				}
			}
		}
		return seen
	}
	type State struct {
		robots []complex128
		g      int
		h      int
	}
	stateKey := func(c []complex128) string {
		buf := make([]byte, len(c)*16)
		for i, r := range c {
			binary.LittleEndian.PutUint64(buf[i*16:], math.Float64bits(real(r)))
			binary.LittleEndian.PutUint64(buf[i*16+8:], math.Float64bits(imag(r)))
		}
		return string(buf)
	}
	estimateRemaining := func(dists map[complex128]int, robots []complex128) int {
		res := 0
		for _, r := range robots {
			res = max(res, dists[r])
		}
		return res
	}
	solution.Part1 = 1
	solution.Part2 = 1
	for _, grid := range grids {
		dists := floodFill(grid)
		robots := grid.FindAll('@')
		res := 0
		for _, start := range robots {
			res += dists[start]
		}
		solution.Part1 *= res

		initial := State{robots: robots, g: 0, h: estimateRemaining(dists, robots)}
		var pq shared.PriorityQueue[State]
		pq.Push(initial, initial.g+initial.h)
		bestSteps := map[string]int{stateKey(initial.robots): 0}
		for pq.Len() > 0 {
			prev, _, _ := pq.Pop()
			if bestSteps[stateKey(prev.robots)] < prev.g {
				continue
			}
			if prev.h == 0 {
				solution.Part2 *= prev.g
				break
			}
			for _, dir := range dirs {
				s := State{g: prev.g + 1}
				for _, r := range prev.robots {
					if grid[r+dir] != '#' {
						r += dir
					}
					s.robots = append(s.robots, r)
				}
				s.h = estimateRemaining(dists, s.robots)
				key := stateKey(s.robots)
				if best, ok := bestSteps[key]; ok && best <= s.g {
					continue
				}
				bestSteps[key] = s.g
				pq.Push(s, s.g+s.h)
			}
		}
	}
	return
}
