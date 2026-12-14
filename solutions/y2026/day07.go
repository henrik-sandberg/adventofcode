package y2026

import (
	"fmt"
	"math/big"
	"strings"

	"adventofcode/solutions/shared"
)

func Day07(input []string) (solution shared.Solution[string, string]) {
	solution.Part1 = day07(input, "SHOVEL")
	solution.Part2 = day07(input, "X")
	return
}

func day07(input []string, target string) string {
	type Instruction struct {
		Kind    string // "at", "from", "between"
		A, B, C string
		X, Y    *big.Rat
	}
	graph := make(map[string][]string)
	addEdge := func(a, b string) {
		graph[a] = append(graph[a], b)
		graph[b] = append(graph[b], a)
	}

	var instructions []Instruction
	for _, s := range input {
		fs := strings.Fields(s)
		inst := Instruction{A: fs[0]}

		switch {
		case fs[2] == "at":
			inst.Kind = "at"
			x, y, _ := strings.Cut(fs[3], ",")
			inst.X = new(big.Rat)
			inst.Y = new(big.Rat)
			inst.X.SetString(x)
			inst.Y.SetString(y)

		case fs[3] == "from":
			inst.Kind = "from"
			x, y, _ := strings.Cut(fs[2], ",")
			inst.X = new(big.Rat)
			inst.Y = new(big.Rat)
			inst.X.SetString(x)
			inst.Y.SetString(y)
			inst.B = fs[4]

			addEdge(inst.A, inst.B)

		case fs[2] == "between":
			inst.Kind = "between"
			inst.B = fs[3]
			inst.C = fs[5]

			addEdge(inst.A, inst.B)
			addEdge(inst.A, inst.C)
		}

		instructions = append(instructions, inst)
	}

	visited := map[string]bool{target: true}
	for queue := []string{target}; len(queue) > 0; {
		curr := queue[0]
		queue = queue[1:]

		for _, next := range graph[curr] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	indices := make(map[string]int)
	getIdx := func(name string) int {
		if name == "" {
			return -1
		}
		if id, ok := indices[name]; ok {
			return id
		}
		idx := len(indices)
		indices[name] = idx
		return idx
	}

	var relevant []Instruction
	for _, inst := range instructions {
		if visited[inst.A] {
			relevant = append(relevant, inst)
			getIdx(inst.A)
			getIdx(inst.B)
			getIdx(inst.C)
		}
	}

	n := len(indices)
	eq := make([][]*big.Rat, len(relevant))
	for i, inst := range relevant {
		eq[i] = make([]*big.Rat, n+2)
		for j := range eq[i] {
			eq[i][j] = new(big.Rat)
		}
		switch inst.Kind {
		case "at":
			eq[i][indices[inst.A]].SetInt64(1)
			eq[i][n].Set(inst.X)
			eq[i][n+1].Set(inst.Y)

		case "from":
			eq[i][indices[inst.A]].SetInt64(1)
			eq[i][indices[inst.B]].SetInt64(-1)
			eq[i][n].Set(inst.X)
			eq[i][n+1].Set(inst.Y)

		case "between":
			eq[i][indices[inst.A]].SetInt64(-2)
			eq[i][indices[inst.B]].SetInt64(1)
			eq[i][indices[inst.C]].SetInt64(1)
		}
	}

	res, err := shared.GaussianElimination(eq, 2)
	if err != nil {
		panic(fmt.Sprintf("could not solve equation: %s", err))
	}

	targetIdx, ok := indices[target]
	if !ok {
		panic("target not found in relevant instructions")
	}

	x := res[targetIdx][0]
	y := res[targetIdx][1]
	if x == nil || y == nil {
		panic("target position is undetermined")
	}

	return fmt.Sprintf("%s,%s", x.FloatString(0), y.FloatString(0))
}
