package y2026

import (
	"cmp"
	"maps"
	"slices"

	"adventofcode/solutions/shared"
)

func Day01(input []string) (solution shared.Solution[int, int]) {
	nums := shared.IntSlice(input)
	counts := shared.Counts(nums)
	frequency := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})
	solution.Part1 = shared.Product(frequency[len(frequency)-3:]...)
	solution.Part2 = shared.Product(frequency[:3]...)
	return
}
