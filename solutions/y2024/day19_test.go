package y2024

import (
	"strings"
	"testing"
)

func TestDay19(t *testing.T) {
	sampleInput := `r, wr, b, g, bwu, rb, gb, br

brwrr
bggr
gbbr
rrbgbr
ubwu
bwurrg
brgr
bbrgwb`

	input := strings.Split(sampleInput, "\n")

	res := Day19(input)

	if expected := 6; expected != res.Part1 {
		t.Errorf("part1: expected %d, got %d", expected, res.Part1)
	}

	if expected := 16; expected != res.Part2 {
		t.Errorf("part2: expected %d, got %d", expected, res.Part2)
	}
}
