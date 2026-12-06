package shared

import (
	"slices"
	"testing"
)

func TestPriorityQueueEmptyPop(t *testing.T) {
	var pq PriorityQueue[string]
	if pq.Len() != 0 {
		t.Fatalf("expected len 0, got %d", pq.Len())
	}
	v, p, ok := pq.Pop()
	if ok || v != "" || p != 0 {
		t.Fatalf("expected zero values and ok=false, got (%q, %d, %v)", v, p, ok)
	}
}

func TestPriorityQueueOrder(t *testing.T) {
	var pq PriorityQueue[string]
	inputs := []struct {
		val  string
		prio int
	}{
		{"five", 5},
		{"one", 1},
		{"three", 3},
		{"neg", -2},
		{"dupA", 3},
		{"zero", 0},
		{"two", 2},
	}
	for _, in := range inputs {
		pq.Push(in.val, in.prio)
	}
	if pq.Len() != len(inputs) {
		t.Fatalf("expected len %d, got %d", len(inputs), pq.Len())
	}

	var gotPrios []int
	for pq.Len() > 0 {
		_, prio, ok := pq.Pop()
		if !ok {
			t.Fatal("expected ok=true while Len() > 0")
		}
		gotPrios = append(gotPrios, prio)
	}

	wantPrios := []int{-2, 0, 1, 2, 3, 3, 5}
	if !slices.Equal(gotPrios, wantPrios) {
		t.Fatalf("got priorities %v, want %v", gotPrios, wantPrios)
	}
}

func TestPriorityQueueInterleaved(t *testing.T) {
	var pq PriorityQueue[int]
	pq.Push(10, 10)
	pq.Push(4, 4)
	pq.Push(7, 7)

	if v, p, ok := pq.Pop(); !ok || v != 4 || p != 4 {
		t.Fatalf("got (%d, %d, %v), want (4, 4, true)", v, p, ok)
	}

	pq.Push(1, 1)
	pq.Push(8, 8)
	pq.Push(6, 6)

	var got []int
	for {
		v, _, ok := pq.Pop()
		if !ok {
			break
		}
		got = append(got, v)
	}
	want := []int{1, 6, 7, 8, 10}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
