package y2026

import (
	"strconv"
	"strings"

	"adventofcode/solutions/shared"
)

func Day05(input []string) (solution shared.Solution[int, int]) {
	parseOp := func(tok string) func(int) int {
		body := strings.TrimSuffix(strings.TrimPrefix(tok, "["), "]")
		if body == "bksp" {
			return func(i int) int { return i / 10 }
		}
		if body == "oct" {
			return func(i int) int {
				res, _ := strconv.Atoi(strconv.FormatInt(int64(i), 8))
				return res
			}
		}
		if arg, ok := strings.CutPrefix(body, "*"); ok {
			d, _ := strconv.Atoi(arg)
			return func(i int) int { return i * d }
		}
		if arg, ok := strings.CutPrefix(body, "/"); ok {
			d, _ := strconv.Atoi(arg)
			return func(i int) int { return i / d }
		}
		if from, to, ok := strings.Cut(body, "->"); ok {
			return func(i int) int {
				v, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(i), from, to))
				return v
			}
		}
		if d, err := strconv.Atoi(body); err == nil {
			return func(i int) int { return i*10 + d }
		}
		panic("unknown op: " + tok)
	}

	var ops []func(int) int
	for tok := range strings.FieldsSeq(input[0]) {
		ops = append(ops, parseOp(tok))
	}

	solution.Part1 = func() int {
		dist := map[int]int{0: 0}
		queue := []int{0}
		sum := 0
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if dist[cur] == 3 {
				continue
			}
			for _, op := range ops {
				next := op(cur)
				if _, ok := dist[next]; !ok {
					dist[next] = dist[cur] + 1
					queue = append(queue, next)
					sum += next
				}
			}
		}
		return sum
	}()

	solution.Part2 = func() int {
		seen := map[int]bool{0: true}
		queue := []int{0}
		sum := 0
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, op := range ops {
				next := op(cur)
				if next < 10_000 && !seen[next] {
					seen[next] = true
					queue = append(queue, next)
					sum += next
				}
			}
		}
		return sum
	}()

	return
}
