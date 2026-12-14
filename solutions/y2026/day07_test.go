package y2026

import (
	"strings"
	"testing"
)

func TestDay07(t *testing.T) {
	sampleInput := `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

	input := strings.Split(sampleInput, "\n")

	res := day07(input, "SHOVEL")

	if expected := "10185,13797"; expected != res {
		t.Errorf("part1: expected %s, got %s", expected, res)
	}
}
