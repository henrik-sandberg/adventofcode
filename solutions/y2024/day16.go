package y2024

import (
	"adventofcode/solutions/shared"
)

func Day16(input []string) (solution shared.Solution[int, int]) {
	m := shared.NewGrid(input)
	type pathkey struct {
		position  complex128
		direction complex128
	}
	start := m.FindAny('S')
	target := m.FindAny('E')
	costs := map[pathkey]int{{start, 1}: 0}
	parents := make(map[pathkey][]pathkey)
	var backtrack []pathkey
	var pq shared.PriorityQueue[pathkey]
	pq.Push(pathkey{start, 1}, 0)
	for pq.Len() > 0 {
		current, cost, _ := pq.Pop()
		if cost > costs[current] {
			continue
		}
		if len(backtrack) > 0 && cost > solution.Part1 {
			break
		}
		if current.position == target {
			solution.Part1 = cost
			backtrack = append(backtrack, current)
			continue
		}
		for _, change := range []struct {
			dir  complex128
			cost int
		}{{1, 1}, {-1i, 1001}, {1i, 1001}} {
			dir := current.direction * change.dir
			next := current.position + dir
			if m[next] == '#' {
				continue
			}
			nextKey := pathkey{next, dir}
			nextCost := cost + change.cost
			if prevCost, ok := costs[nextKey]; !ok || nextCost < prevCost {
				costs[nextKey] = nextCost
				parents[nextKey] = []pathkey{current}
				pq.Push(nextKey, nextCost)
			} else if prevCost == nextCost {
				parents[nextKey] = append(parents[nextKey], current)
			}
		}
	}
	bestTiles := make(map[complex128]bool)
	for len(backtrack) > 0 {
		current := backtrack[0]
		backtrack = backtrack[1:]
		bestTiles[current.position] = true
		backtrack = append(backtrack, parents[current]...)
		delete(parents, current)
	}
	solution.Part2 = len(bestTiles)
	return
}
