package y2026

import (
	"testing"
)

func TestDay02(t *testing.T) {
	for _, test := range []struct {
		program  string
		distance int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	} {
		res := Day02([]string{test.program})
		if expected := test.distance; expected != res.Part1 {
			t.Errorf("part1: expected %d, got %d", expected, res.Part1)
		}
	}

	for _, test := range []struct {
		program  string
		distance int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	} {
		res := Day02([]string{test.program})
		if expected := test.distance; expected != res.Part2 {
			t.Errorf("part2: expected %d, got %d", expected, res.Part2)
		}
	}
}
