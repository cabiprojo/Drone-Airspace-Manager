package planner

import (
	"errors"

	"container/heap"

	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/airspace"
)

// Config holds planner's tunable numbers
type Config struct {
	MaxSlots int                    // how many slots past the start we will search
	Blocked  map[airspace.Cell]bool // static obstacles and no-fly cells, blocked at every slot
}

// Planner finds routes through space and time. it only reads the table
type Planner struct {
	table *airspace.Table
	cfg   Config
}

func New(table *airspace.Table, cfg Config) *Planner {
	return &Planner{table: table, cfg: cfg}
}

// Plan returns the fastest conflict-free route from start to goal, beginning at startSlot
// first step is (start, startSlot)
func (p *Planner) Plan(mission string, start, goal airspace.Cell, startSlot airspace.Slot) ([]airspace.Step, error) {
	// reject requests that can't work
	if start.Z != goal.Z {
		return nil, errors.New("start and goal must be on the same layer")
	}
	if p.cfg.Blocked[start] || p.cfg.Blocked[goal] {
		return nil, errors.New("start or goal is blocked")
	}
	first := airspace.Step{Cell: start, Slot: startSlot}
	if c := p.table.Check(mission, first); c != nil {
		return nil, c
	}

	// set up the search
	open := &queue{}
	heap.Push(open, &node{step: first, g: 0, f: heuristic(start, goal)})
	seen := make(map[airspace.Step]bool)

	// always expand the most promising node
	for open.Len() > 0 {
		cur := heap.Pop(open).(*node)
		if cur.step.Cell == goal {
			return buildPath(cur), nil
		}
		if seen[cur.step] {
			continue
		}
		seen[cur.step] = true
		if cur.g >= p.cfg.MaxSlots {
			continue
		}

		// try each move: wait or step to a neighbor, one slot later
		for _, m := range moves {
			next := airspace.Step{
				Cell: airspace.Cell{X: cur.step.Cell.X + m[0], Y: cur.step.Cell.Y + m[1], Z: cur.step.Cell.Z},
				Slot: cur.step.Slot + 1,
			}
			if p.cfg.Blocked[next.Cell] || seen[next] {
				continue
			}
			if p.table.Check(mission, next) != nil {
				continue
			}
			g := cur.g + 1
			heap.Push(open, &node{step: next, g: g, f: g + heuristic(next.Cell, goal), parent: cur})
		}
	}

	return nil, errors.New("no route within the search horizon")

}

// buildPath follows parent links back to the start and returns the route in order.
func buildPath(n *node) []airspace.Step {
	var rev []airspace.Step
	for ; n != nil; n = n.parent {
		rev = append(rev, n.step)
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}
