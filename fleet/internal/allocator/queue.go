package allocator

import "sort"

// Queue holds orders that are waiting for a drone
// orders come out highest priority first, then oldest first
type Queue struct {
	orders []Order
}

// before reports whether a should be served before b
func before(a, b Order) bool {
	if a.Priority != b.Priority {
		return a.Priority > b.Priority // emergency before routine
	}
	if a.CreatedS != b.CreatedS {
		return a.CreatedS < b.CreatedS // older first
	}
	return a.ID < b.ID // tie-break so the order is always the same
}

// Add puts an order in the queue
// adding an ID that is already waiting does nothing
func (q *Queue) Add(o Order) {
	for _, e := range q.orders {
		if e.ID == o.ID {
			return
		}
	}
	q.orders = append(q.orders, o)
	sort.SliceStable(q.orders, func(i, j int) bool { return before(q.orders[i], q.orders[j]) })
}

// Orders returns a copy of the waiting orders, in the order they should be served
func (q *Queue) Orders() []Order {
	return append([]Order(nil), q.orders...)
}

// Remove takes an order out of the queue, and reports whether it was there
func (q *Queue) Remove(id string) bool {
	for i, o := range q.orders {
		if o.ID == id {
			q.orders = append(q.orders[:i], q.orders[i+1:]...)
			return true
		}
	}
	return false
}

func (q *Queue) Len() int { return len(q.orders) }
