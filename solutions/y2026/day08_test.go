package y2026

import (
	"strings"
	"testing"
)

func TestDay08(t *testing.T) {
	sampleInput := `Seed: abcde
Password start: 60
Password length: 8`

	input := strings.Split(sampleInput, "\n")

	res := Day08(input)

	if expected := "dceacbed"; expected != res.Part1 {
		t.Errorf("part1: expected %s, got %s", expected, res.Part1)
	}

	if expected := "edebcaac"; expected != res.Part2 {
		t.Errorf("part2: expected %s, got %s", expected, res.Part2)
	}
}
