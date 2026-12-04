package y2026

import (
	"strings"
	"testing"
)

func TestDay03(t *testing.T) {
	sampleInput := `#.#.#
.....
#.#.#
.....
#.#.#`

	input := strings.Split(sampleInput, "\n")

	res := Day03(input)

	if expected := 5; expected != res.Part1 {
		t.Errorf("part1: expected %d, got %d", expected, res.Part1)
	}

	if expected := 6; expected != res.Part2 {
		t.Errorf("part2: expected %d, got %d", expected, res.Part2)
	}
}
