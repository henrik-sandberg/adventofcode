package y2026

import (
	"strings"
	"testing"
)

func TestDay10(t *testing.T) {
	sampleInput := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	input := strings.Split(sampleInput, "\n")

	res := Day01(input)

	if expected := 186276; expected != res.Part1 {
		t.Errorf("part1: expected %d, got %d", expected, res.Part1)
	}

	if expected := 193050; expected != res.Part2 {
		t.Errorf("part2: expected %d, got %d", expected, res.Part2)
	}
}
