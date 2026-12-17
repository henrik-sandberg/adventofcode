package y2026

import (
	"strings"
	"testing"
)

func TestDay09(t *testing.T) {
	sampleInput := `...#..
......
F...F.
L..7..
......
...#..`

	input := strings.Split(sampleInput, "\n")

	res := Day09(input)

	if expected := 290521; expected != res.Part1 {
		t.Errorf("part1: expected %d, got %d", expected, res.Part1)
	}

	if expected := 0; expected != res.Part2 {
		t.Errorf("part2: expected %d, got %d", expected, res.Part2)
	}
}
