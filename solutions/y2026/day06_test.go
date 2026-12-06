package y2026

import (
	"strings"
	"testing"
)

func TestDay06(t *testing.T) {
	sampleInput := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

	input := strings.Split(sampleInput, "\n")

	res := day06solver(input, "7", map[string]complex128{
		"1": 11 + 20i,
		"2": 10 + 22i,
		"3": 12 + 20i,
	})

	if expected := "6"; expected != res.Part1 {
		t.Errorf("part1: expected %s, got %s", expected, res.Part1)
	}

	if expected := "12,22"; expected != res.Part2 {
		t.Errorf("part2: expected %s, got %s", expected, res.Part2)
	}
}
