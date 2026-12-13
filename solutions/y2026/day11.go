package y2026

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"adventofcode/solutions/shared"
)

func Day11(input []string) (solution shared.Solution[int, int]) {
	type Instruction struct {
		Op        byte // '+' or '-'
		Value     int
		Condition byte // '<' or '>'
		Threshold int
	}
	parse := func(s string) Instruction {
		fs := strings.Fields(s)
		inst := Instruction{Op: fs[3][0]}
		if inst.Op == '+' {
			inst.Value, _ = strconv.Atoi(fs[4])
		} else {
			inst.Value, _ = strconv.Atoi(fs[2])
		}
		if len(fs) > 5 {
			inst.Condition = fs[7][0]
			inst.Threshold, _ = strconv.Atoi(fs[8])
		}
		return inst
	}
	instructions := make([]Instruction, len(input))
	for i, s := range input {
		instructions[i] = parse(s)
	}

	acc := 2026
	for _, inst := range instructions {
		if inst.Condition == '<' && acc >= inst.Threshold || inst.Condition == '>' && acc <= inst.Threshold {
			continue
		}
		if inst.Op == '+' {
			acc += inst.Value
		} else {
			acc = inst.Value - acc
		}
	}
	solution.Part1 = acc

	type Range struct {
		Start, Length int
	}
	split := func(r Range, threshold int) (Range, Range) {
		end := r.Start + r.Length
		left := Range{r.Start, max(0, min(end, threshold)-r.Start)}
		right := Range{max(r.Start, threshold), max(0, end-max(r.Start, threshold))}
		return left, right
	}
	merge := func(rs []Range) []Range {
		if len(rs) == 0 {
			return nil
		}
		slices.SortFunc(rs, func(a, b Range) int {
			return cmp.Compare(a.Start, b.Start)
		})
		out := rs[:1]
		for _, r := range rs[1:] {
			last := &out[len(out)-1]
			end := max(last.Start+last.Length, r.Start+r.Length)
			if r.Start <= last.Start+last.Length {
				last.Length = end - last.Start
			} else {
				out = append(out, r)
			}
		}
		return out
	}
	reverse := func(r Range, inst Instruction) Range {
		if inst.Op == '+' {
			r.Start -= inst.Value
		} else {
			r.Start = inst.Value - (r.Start + r.Length - 1)
		}
		return r
	}

	valid := []Range{{Start: 2026, Length: 1}}
	for _, inst := range slices.Backward(instructions) {
		var tmp []Range
		threshold := inst.Threshold
		if inst.Condition == '>' {
			threshold++
		}
		for _, r := range valid {
			transformed := reverse(r, inst)

			if inst.Condition == 0 {
				tmp = append(tmp, transformed)
				continue
			}
			left, right := split(transformed, threshold)
			if inst.Condition == '<' {
				tmp = append(tmp, left)
			} else {
				tmp = append(tmp, right)
			}

			// Unchanged branch.
			left, right = split(r, threshold)
			if inst.Condition == '<' {
				tmp = append(tmp, right)
			} else {
				tmp = append(tmp, left)
			}
		}
		valid = merge(tmp)
	}
	for _, r := range valid {
		solution.Part2 += r.Length
	}
	return
}
