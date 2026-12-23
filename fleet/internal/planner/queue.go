package planner

import "github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/airspace"

// node is one state in the search: a cell at a moment in time, plus how we got there
type node struct {
	step   airspace.Step // the cell and slot this node represents
	g      int           // cost so far: slots elapsed since the start
	f      int           // g plus the estimated slots still to go
	parent *node         // the node we came from, used to rebuild the route
}

// queue is a priority queue of nodes, lowest f first.
// It implements heap.Interface from container/heap.
type queue []*node

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].f < q[j].f }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }

func (q *queue) Push(x any) { *q = append(*q, x.(*node)) }

func (q *queue) Pop() any {
	old := *q
	n := len(old)
	x := old[n-1]
	*q = old[:n-1]
	return x
}

// heuristic is a lower bound on the slots still needed to get from a to b (manhattan distance in cells)
func heuristic(a, b airspace.Cell) int {
	return abs(a.X-b.X) + abs(a.Y-b.Y)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// moves are the five things a drone can do in one slot: wait, or step to a neighboring cell
// each is a change in (X, Y)
var moves = [...][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}}
