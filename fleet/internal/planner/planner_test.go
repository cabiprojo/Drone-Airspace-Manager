package planner

import (
	"math/rand"
	"testing"

	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/airspace"
)

func airCfg() airspace.Config {
	return airspace.Config{
		CellSizeM:      10,
		LayerAltsM:     []float64{30, 45, 60},
		SlotLenS:       1,
		MinSeparationM: 10,
	}
}

func newPlanner(t *testing.T, blocked []airspace.Cell, maxSlots int) (*Planner, *airspace.Table) {
	t.Helper()
	tb, err := airspace.NewTable(airCfg())
	if err != nil {
		t.Fatal(err)
	}
	set := make(map[airspace.Cell]bool)
	for _, c := range blocked {
		set[c] = true
	}
	return New(tb, Config{MaxSlots: maxSlots, Blocked: set}), tb
}

func cell(x, y int) airspace.Cell { return airspace.Cell{X: x, Y: y, Z: 0} }

// checkShape asserts the basics every route must satisfy: it starts where and
// when asked, ends on the goal, and each step is one slot later and at most
// one cell away (wait, or one step north/south/east/west).
func checkShape(t *testing.T, path []airspace.Step, start, goal airspace.Cell, startSlot airspace.Slot) {
	t.Helper()
	if len(path) == 0 {
		t.Fatal("empty path")
	}
	if path[0].Cell != start || path[0].Slot != startSlot {
		t.Errorf("path starts at %v, want %v at slot %d", path[0], start, startSlot)
	}
	if last := path[len(path)-1]; last.Cell != goal {
		t.Errorf("path ends at %v, want goal %v", last.Cell, goal)
	}
	for i := 1; i < len(path); i++ {
		a, b := path[i-1], path[i]
		dist := abs(a.Cell.X-b.Cell.X) + abs(a.Cell.Y-b.Cell.Y)
		if b.Slot != a.Slot+1 || dist > 1 || a.Cell.Z != b.Cell.Z {
			t.Fatalf("bad move %v -> %v", a, b)
		}
	}
}

func arrival(path []airspace.Step) airspace.Slot { return path[len(path)-1].Slot }

func TestPlanStraightLine(t *testing.T) {
	p, _ := newPlanner(t, nil, 20)
	path, err := p.Plan("A", cell(0, 0), cell(3, 0), 0)
	if err != nil {
		t.Fatal(err)
	}
	checkShape(t, path, cell(0, 0), cell(3, 0), 0)
	if len(path) != 4 || arrival(path) != 3 {
		t.Errorf("got %d steps arriving slot %d, want 4 steps arriving slot 3", len(path), arrival(path))
	}
}

func TestPlanStartSlotIsRespected(t *testing.T) {
	p, _ := newPlanner(t, nil, 20)
	path, err := p.Plan("A", cell(0, 0), cell(2, 0), 7)
	if err != nil {
		t.Fatal(err)
	}
	checkShape(t, path, cell(0, 0), cell(2, 0), 7)
	if arrival(path) != 9 {
		t.Errorf("arrival slot %d, want 9", arrival(path))
	}
}

func TestPlanStartEqualsGoal(t *testing.T) {
	p, _ := newPlanner(t, nil, 20)
	path, err := p.Plan("A", cell(2, 2), cell(2, 2), 4)
	if err != nil || len(path) != 1 {
		t.Fatalf("path %v err %v, want a single step", path, err)
	}
}

// Obstacle in the way, open sky around it: the route must detour. The
// shortest detour around one blocked cell on a straight line costs 2 extra slots.
func TestPlanGoesAroundObstacle(t *testing.T) {
	p, _ := newPlanner(t, []airspace.Cell{cell(2, 0)}, 20)
	path, err := p.Plan("A", cell(0, 0), cell(4, 0), 0)
	if err != nil {
		t.Fatal(err)
	}
	checkShape(t, path, cell(0, 0), cell(4, 0), 0)
	for _, st := range path {
		if st.Cell == cell(2, 0) {
			t.Fatal("route goes through the blocked cell")
		}
	}
	if arrival(path) != 6 {
		t.Errorf("arrival slot %d, want 6 (4 straight + 2 detour)", arrival(path))
	}
}

// One-cell-wide corridor along y=0 (walls on both sides). Mission A sits in
// the middle at slots 1 and 2, so B cannot get past by going around: it must
// wait at the start, then go.
func TestPlanWaitsInsteadOfGoingAround(t *testing.T) {
	var walls []airspace.Cell
	for x := -1; x <= 5; x++ {
		walls = append(walls, cell(x, 1), cell(x, -1))
	}
	walls = append(walls, cell(-1, 0), cell(5, 0))
	p, tb := newPlanner(t, walls, 20)

	if err := tb.ReservePath("A", []airspace.Step{
		{Cell: cell(2, 0), Slot: 1}, {Cell: cell(2, 0), Slot: 2},
	}); err != nil {
		t.Fatal(err)
	}
	path, err := p.Plan("B", cell(0, 0), cell(4, 0), 0)
	if err != nil {
		t.Fatal(err)
	}
	checkShape(t, path, cell(0, 0), cell(4, 0), 0)
	// A blocks (1,0), (2,0), (3,0) at slots 1 and 2 (its buffer), so B holds at
	// (0,0) until slot 2, enters (1,0) at slot 3 and reaches the goal at slot 6.
	if arrival(path) != 6 {
		t.Errorf("arrival slot %d, want 6", arrival(path))
	}
	waited := false
	for i := 1; i < len(path); i++ {
		if path[i].Cell == path[i-1].Cell {
			waited = true
		}
	}
	if !waited {
		t.Error("expected the route to include a wait")
	}
}

func TestPlanNoRoute(t *testing.T) {
	// goal (4,0) walled in on all four sides
	walls := []airspace.Cell{cell(3, 0), cell(5, 0), cell(4, 1), cell(4, -1)}
	p, _ := newPlanner(t, walls, 12)
	if _, err := p.Plan("A", cell(0, 0), cell(4, 0), 0); err == nil {
		t.Error("expected an error for an unreachable goal")
	}
}

func TestPlanRejectsBadRequests(t *testing.T) {
	p, tb := newPlanner(t, []airspace.Cell{cell(5, 5)}, 20)
	_ = tb.ReservePath("A", []airspace.Step{{Cell: cell(0, 0), Slot: 0}})
	tests := []struct {
		name        string
		start, goal airspace.Cell
	}{
		{"goal is an obstacle", cell(0, 3), cell(5, 5)},
		{"start is an obstacle", cell(5, 5), cell(0, 3)},
		{"different layers", cell(0, 3), airspace.Cell{X: 1, Y: 3, Z: 1}},
		{"start held by another mission", cell(0, 0), cell(3, 3)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := p.Plan("B", tc.start, tc.goal, 0); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

// The horizon boundary: a goal 5 slots away is reachable with MaxSlots 5, not 4.
func TestPlanMaxSlotsBoundary(t *testing.T) {
	for _, tc := range []struct {
		maxSlots int
		wantErr  bool
	}{{5, false}, {4, true}} {
		p, _ := newPlanner(t, nil, tc.maxSlots)
		_, err := p.Plan("A", cell(0, 0), cell(5, 0), 0)
		if (err != nil) != tc.wantErr {
			t.Errorf("MaxSlots=%d: err=%v, wantErr=%v", tc.maxSlots, err, tc.wantErr)
		}
	}
}

// The key test. Plan many missions, one after another, on one shared table,
// with random obstacles. Every plan the planner returns must (1) be accepted
// by ReservePath, and (2) leave vehicles at least MinSeparationM apart at
// every slot, measured on real positions.
func TestEveryPlanIsReservableAndSafe(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	cfg := airCfg()
	planned := 0
	for run := 0; run < 200; run++ {
		tb, _ := airspace.NewTable(cfg)
		blocked := map[airspace.Cell]bool{}
		for i := 0; i < 6; i++ {
			blocked[cell(rng.Intn(8), rng.Intn(8))] = true
		}
		p := New(tb, Config{MaxSlots: 30, Blocked: blocked})

		bySlot := map[airspace.Slot][]airspace.Position{}
		for m := 0; m < 6; m++ {
			id := string(rune('A' + m))
			start, goal := cell(rng.Intn(8), rng.Intn(8)), cell(rng.Intn(8), rng.Intn(8))
			path, err := p.Plan(id, start, goal, airspace.Slot(rng.Intn(4)))
			if err != nil {
				continue // no route is a legitimate answer
			}
			planned++
			if err := tb.ReservePath(id, path); err != nil {
				t.Fatalf("run %d: planner returned a path the table rejects: %v", run, err)
			}
			for _, st := range path {
				x, y, z := cfg.Center(st.Cell)
				bySlot[st.Slot] = append(bySlot[st.Slot], airspace.Position{ID: id, X: x, Y: y, Z: z})
			}
		}
		for slot, ps := range bySlot {
			if v := airspace.Violations(ps, cfg.MinSeparationM); len(v) > 0 {
				t.Fatalf("run %d slot %d: vehicles too close: %+v", run, slot, v)
			}
		}
	}
	if planned < 300 {
		t.Fatalf("only %d plans succeeded, the test is not exercising enough", planned)
	}
}

// With no other traffic, the planner must find the fastest route. We check it
// against a plain breadth-first search, which is slow but obviously correct.
// This is what catches a heuristic that overestimates.
func TestPlanIsFastestWithoutTraffic(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	compared := 0
	for run := 0; run < 300; run++ {
		blocked := map[airspace.Cell]bool{}
		for i := 0; i < 20; i++ {
			blocked[cell(rng.Intn(8), rng.Intn(8))] = true
		}
		start, goal := cell(rng.Intn(8), rng.Intn(8)), cell(rng.Intn(8), rng.Intn(8))
		if blocked[start] || blocked[goal] {
			continue
		}
		want := bfsDistance(blocked, start, goal)
		tb, _ := airspace.NewTable(airCfg())
		path, err := New(tb, Config{MaxSlots: 80, Blocked: blocked}).Plan("A", start, goal, 0)
		if want < 0 {
			if err == nil {
				t.Fatalf("run %d: BFS says unreachable but planner found a route", run)
			}
			continue
		}
		if err != nil {
			t.Fatalf("run %d: BFS says %d slots, planner failed: %v", run, want, err)
		}
		compared++
		if got := int(arrival(path)); got != want {
			t.Fatalf("run %d: planner takes %d slots, fastest is %d (start %v goal %v)", run, got, want, start, goal)
		}
	}
	if compared < 100 {
		t.Fatalf("only %d cases compared", compared)
	}
}

// bfsDistance returns the fewest moves from start to goal, or -1 if unreachable.
// The search area is a box well outside the obstacles, so detours are possible.
func bfsDistance(blocked map[airspace.Cell]bool, start, goal airspace.Cell) int {
	dist := map[airspace.Cell]int{start: 0}
	queue := []airspace.Cell{start}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if c == goal {
			return dist[c]
		}
		for _, m := range moves[1:] { // skip the wait move
			n := cell(c.X+m[0], c.Y+m[1])
			if _, ok := dist[n]; ok || blocked[n] || n.X < -5 || n.X > 12 || n.Y < -5 || n.Y > 12 {
				continue
			}
			dist[n] = dist[c] + 1
			queue = append(queue, n)
		}
	}
	return -1
}
