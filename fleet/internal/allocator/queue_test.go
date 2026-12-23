package allocator

import "testing"

func ids(os []Order) []string {
	var out []string
	for _, o := range os {
		out = append(out, o.ID)
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestQueueOrdersByPriorityThenAge(t *testing.T) {
	var q Queue
	q.Add(Order{ID: "routine-5", Priority: Routine, CreatedS: 5})
	q.Add(Order{ID: "emerg-50", Priority: Emergency, CreatedS: 50})
	q.Add(Order{ID: "routine-1", Priority: Routine, CreatedS: 1})
	q.Add(Order{ID: "emerg-10", Priority: Emergency, CreatedS: 10})
	want := []string{"emerg-10", "emerg-50", "routine-1", "routine-5"}
	if got := ids(q.Orders()); !equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestQueueTieBreaksByID(t *testing.T) {
	var q Queue
	q.Add(Order{ID: "b", Priority: Routine, CreatedS: 1})
	q.Add(Order{ID: "a", Priority: Routine, CreatedS: 1})
	if got := ids(q.Orders()); !equal(got, []string{"a", "b"}) {
		t.Errorf("order = %v, want [a b]", got)
	}
}

func TestQueueIgnoresDuplicateIDs(t *testing.T) {
	var q Queue
	q.Add(Order{ID: "a", Priority: Routine, CreatedS: 1})
	q.Add(Order{ID: "a", Priority: Emergency, CreatedS: 2})
	if q.Len() != 1 {
		t.Errorf("Len = %d, want 1", q.Len())
	}
}

func TestQueueRemove(t *testing.T) {
	var q Queue
	for _, id := range []string{"a", "b", "c"} {
		q.Add(Order{ID: id, Priority: Routine, CreatedS: 1})
	}
	if !q.Remove("b") {
		t.Error("Remove(b) = false, want true")
	}
	if q.Remove("zzz") {
		t.Error("Remove of an unknown ID = true, want false")
	}
	if got := ids(q.Orders()); !equal(got, []string{"a", "c"}) {
		t.Errorf("after removing b: %v", got)
	}
}

// Dispatch will loop over Orders() and Remove the ones it assigns. That must
// visit every order, which only works if Orders() is a copy.
func TestRemovingWhileIteratingVisitsEverything(t *testing.T) {
	var q Queue
	for _, id := range []string{"a", "b", "c", "d"} {
		q.Add(Order{ID: id, Priority: Routine, CreatedS: 1})
	}
	visited := 0
	for _, o := range q.Orders() {
		visited++
		q.Remove(o.ID)
	}
	if visited != 4 || q.Len() != 0 {
		t.Errorf("visited %d, left %d; want 4 and 0", visited, q.Len())
	}
}
