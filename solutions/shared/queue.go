package shared

// PriorityQueue is a generic min-heap where lower priority numbers are popped first.
// The zero value is an empty queue ready to use.
type PriorityQueue[T any] struct {
	items []pqItem[T]
}

type pqItem[T any] struct {
	value    T
	priority int
}

// Len returns the number of items currently in the queue.
func (pq *PriorityQueue[T]) Len() int {
	return len(pq.items)
}

// Push inserts value with the given priority. Lower priority numbers have higher
// precedence and will be returned by Pop first.
func (pq *PriorityQueue[T]) Push(value T, priority int) {
	pq.items = append(pq.items, pqItem[T]{value: value, priority: priority})
	for i := len(pq.items) - 1; i > 0; {
		parent := (i - 1) / 2
		if pq.items[parent].priority <= pq.items[i].priority {
			break
		}
		pq.items[parent], pq.items[i] = pq.items[i], pq.items[parent]
		i = parent
	}
}

// Pop removes and returns the item with the lowest priority number, along with
// its priority and true. If the queue is empty, it returns the zero value, 0, false.
func (pq *PriorityQueue[T]) Pop() (T, int, bool) {
	var zero T
	n := len(pq.items)
	if n == 0 {
		return zero, 0, false
	}
	top := pq.items[0]
	n--
	pq.items[0] = pq.items[n]
	pq.items[n] = pqItem[T]{} // Clear trailing slot so GC can reclaim references
	pq.items = pq.items[:n]

	for i := 0; ; {
		left := 2*i + 1
		if left >= n {
			break
		}
		smallest := left
		if right := left + 1; right < n && pq.items[right].priority < pq.items[left].priority {
			smallest = right
		}
		if pq.items[i].priority <= pq.items[smallest].priority {
			break
		}
		pq.items[i], pq.items[smallest] = pq.items[smallest], pq.items[i]
		i = smallest
	}
	return top.value, top.priority, true
}
