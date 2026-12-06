package y2026

import (
	"fmt"
	"math/cmplx"
	"slices"
	"strings"

	"adventofcode/solutions/shared"
)

func Day06(input []string) (solution shared.Solution[string, string]) {
	return day06solver(input, "2026", map[string]complex128{
		"1": 47 + 30i,
		"2": 29 + 59i,
		"3": 56 + 35i,
	})
}

func day06solver(input []string, targetID string, expectedCoordinates map[string]complex128) (solution shared.Solution[string, string]) {
	graph := make(map[string][]string)
	for _, line := range input {
		from, targets, _ := strings.Cut(line, "-")
		for target := range strings.SplitSeq(targets, ",") {
			graph[from] = append(graph[from], target)
			graph[target] = append(graph[target], from)
		}
	}

	distancesFrom := func(start string) map[string]int {
		seen := map[string]int{start: 0}
		queue := []string{start}
		for len(queue) > 0 {
			prev := queue[0]
			queue = queue[1:]
			for _, next := range graph[prev] {
				if _, ok := seen[next]; !ok {
					seen[next] = seen[prev] + 1
					queue = append(queue, next)
				}
			}
		}
		return seen
	}

	var corners []string
	for p, n := range graph {
		if len(n) == 2 {
			corners = append(corners, p)
		}
	}
	origo := corners[0]
	distA := distancesFrom(origo)
	adjacentCorner := slices.MinFunc(corners[1:], func(a, b string) int {
		return distA[a] - distA[b]
	})
	distB := distancesFrom(adjacentCorner)
	side := distA[adjacentCorner]
	for k, d := range distA {
		if d == side && distB[k] == d {
			solution.Part1 = k
			break
		}
	}

	localCoord := func(p string) complex128 {
		x := (distA[p] - distB[p] + side) / 2
		y := (distA[p] + distB[p] - side) / 2
		return complex(float64(x), float64(y))
	}

	findTransform := func() func(complex128) complex128 {
		var pivot string
		for pivot = range expectedCoordinates {
			break
		}
		for _, rot := range []complex128{1, 1i, -1, -1i} {
		next:
			for _, flip := range []bool{false, true} {
				var offset complex128
				transform := func(z complex128) complex128 {
					if flip {
						z = cmplx.Conj(z)
					}
					return z*rot + offset
				}
				offset = expectedCoordinates[pivot] - transform(localCoord(pivot))
				for id, want := range expectedCoordinates {
					if transform(localCoord(id)) != want {
						continue next
					}
				}
				return transform
			}
		}
		panic("no matching transformation")
	}

	transform := findTransform()
	ans := transform(localCoord(targetID))
	solution.Part2 = fmt.Sprintf("%d,%d", int(real(ans)), int(imag(ans)))
	return
}
