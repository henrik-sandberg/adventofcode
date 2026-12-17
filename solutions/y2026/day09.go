package y2026

import (
	"adventofcode/solutions/shared"
	"maps"
	"slices"
)

func Day09(input []string) (solution shared.Solution[int, int]) {
	type Pipe struct {
		u, v complex128
	}
	type Tile struct {
		Pipe
		known bool
	}
	pipes := map[byte]Pipe{
		'|': {1i, -1i}, '-': {1, -1}, 'F': {1, 1i}, '7': {-1, 1i}, 'L': {1, -1i}, 'J': {-1, -1i},
	}
	cost := map[Pipe]int{
		{1i, -1i}: 2, {1, -1}: 3, {1, 1i}: 5, {-1, 1i}: 7, {1, -1i}: 11, {-1, -1i}: 13,
	}
	grid := make(map[complex128]Tile)
	for k, v := range shared.NewGrid(input) {
		if p, ok := pipes[v]; ok {
			grid[k] = Tile{Pipe: p, known: true}
		} else if v == '.' {
			grid[k] = Tile{known: false}
		}
	}

	deduce := func(c complex128) []Pipe {
		opts := slices.Collect(maps.Values(pipes))
		for _, dir := range []complex128{1, 1i, -1, -1i} {
			if n, ok := grid[c+dir]; ok {
				if !n.known {
					continue
				}
				if dir == -n.u || dir == -n.v {
					opts = slices.DeleteFunc(opts, func(p Pipe) bool {
						return p.u != dir && p.v != dir // Requires connection
					})
					continue
				}
			}
			opts = slices.DeleteFunc(opts, func(p Pipe) bool {
				return p.u == dir || p.v == dir // Forbids connection
			})
		}
		return opts
	}

	for {
		updated := false
		for c, v := range grid {
			if !v.known {
				opts := deduce(c)
				if len(opts) == 1 {
					grid[c] = Tile{Pipe: opts[0], known: true}
					updated = true
				}
			}
		}
		if !updated {
			break
		}
	}
	for k, v := range grid {
		solution.Part1 += cost[v.Pipe] * (1 + int(real(k))*1000 + int(imag(k)))
	}

	/*
		var candidates []complex128
		for c, v := range grid {
			if !v.known {
				candidates = append(candidates, c)
			}
		}
		slices.SortFunc(candidates, func(a, b complex128) int {
			return len(deduce(a)) - len(deduce(b))
		})

		height, width := len(input), len(input[0])
		index := func(c complex128) int {
			return int(imag(c))*width + int(real(c))
		}
		dsu := shared.NewDSU(height * width)
		for pos, tile := range grid {
			for _, dir := range []complex128{tile.u, tile.v} {
				n := pos + dir
				if t, ok := grid[n]; ok && (t.u == -dir || t.v == -dir) {
					dsu.Union(index(pos), index(n))
				}
			}
		}

		var dfs func(*shared.DSU) bool
		dfs = func(d *shared.DSU) bool {
			var pos complex128
			found := false
			for _, ca := range candidates {
				if !grid[ca].known {
					pos = ca
					found = true
					break
				}
			}

			// Everything has been assigned.
			if !found {
				return true
			}

			// Recalculate options using the current constraints.
			opts := deduce(pos)

			for _, p := range opts {
				grid[pos] = Tile{Pipe: p, known: true}

				nextDSU := d.Clone()

				mergedU := nextDSU.Union(
					index(pos),
					index(pos+p.u),
				)
				mergedV := nextDSU.Union(
					index(pos),
					index(pos+p.v),
				)

				components := len(slices.Collect(nextDSU.Components()))

				invalid := (!mergedU || !mergedV) && components > 1

				if !invalid && dfs(nextDSU) {
					return true
				}

				// Backtrack.
				grid[pos] = Tile{}
			}

			return false
		}
		dfs(dsu)

		for k, v := range grid {
			solution.Part2 += cost[v.Pipe] * (1 + int(real(k))*1000 + int(imag(k)))
		}
	*/

	return
}
