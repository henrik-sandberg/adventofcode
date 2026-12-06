package y2026

import (
	"strings"
	"testing"
)

func TestDay05(t *testing.T) {
	sampleInput := `[9] [*9] [/2] [1->9] [oct] [bksp]`

	input := strings.Split(sampleInput, "\n")

	res := Day05(input)

	if expected := 4268; expected != res.Part1 {
		t.Errorf("part1: expected %d, got %d", expected, res.Part1)
	}

	if expected := 35332647; expected != res.Part2 {
		t.Errorf("part2: expected %d, got %d", expected, res.Part2)
	}
}
