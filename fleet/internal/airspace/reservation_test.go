package airspace

import "testing"

func newTable(t *testing.T) *Table {
	t.Helper()
	tb, err := NewTable(testCfg())
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

func step(x, y, z int, s Slot) Step { return Step{Cell{x, y, z}, s} }

// A holds cell (5,5) layer 0 at slot 3. Can B take another step?
func TestReserveConflicts(t *testing.T) {
	tests := []struct {
		name      string
		other     Step
		wantClash bool
	}{
		{"same cell, same slot", step(5, 5, 0, 3), true},
		{"adjacent cell is inside the buffer", step(6, 5, 0, 3), true},
		{"diagonal cell is inside the buffer", step(6, 6, 0, 3), true},
		{"two cells away is outside the buffer", step(7, 5, 0, 3), false},
		{"same cell, different slot", step(5, 5, 0, 4), false},
		{"same x/y, different layer", step(5, 5, 1, 3), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tb := newTable(t)
			if err := tb.ReservePath("A", []Step{step(5, 5, 0, 3)}); err != nil {
				t.Fatal(err)
			}
			err := tb.ReservePath("B", []Step{tc.other})
			if (err != nil) != tc.wantClash {
				t.Fatalf("clash = %v, want %v (err: %v)", err != nil, tc.wantClash, err)
			}
		})
	}
}

func TestConflictReportsWhoIsInTheWay(t *testing.T) {
	tb := newTable(t)
	_ = tb.ReservePath("A", []Step{step(5, 5, 0, 3)})
	c := tb.Check("B", step(6, 5, 0, 3))
	if c == nil || c.Holder != "A" || c.Cell != (Cell{5, 5, 0}) || c.Slot != 3 {
		t.Errorf("Check = %+v, want conflict with A at {5 5 0} slot 3", c)
	}
}

// Two drones swapping cells between slots must be refused.
func TestSwapIsRejected(t *testing.T) {
	tb := newTable(t)
	_ = tb.ReservePath("A", []Step{step(5, 5, 0, 1), step(6, 5, 0, 2)})
	err := tb.ReservePath("B", []Step{step(6, 5, 0, 1), step(5, 5, 0, 2)})
	if err == nil {
		t.Fatal("swap was allowed")
	}
}

func TestReservePathIsAllOrNothing(t *testing.T) {
	tb := newTable(t)
	_ = tb.ReservePath("A", []Step{step(9, 9, 0, 2)})
	// First two steps are free, the last one conflicts with A.
	err := tb.ReservePath("B", []Step{step(0, 0, 0, 0), step(1, 0, 0, 1), step(9, 9, 0, 2)})
	if err == nil {
		t.Fatal("expected a conflict")
	}
	if _, ok := tb.Holder(Cell{0, 0, 0}, 0); ok {
		t.Error("failed ReservePath left step 1 reserved")
	}
	if _, ok := tb.Holder(Cell{1, 0, 0}, 1); ok {
		t.Error("failed ReservePath left step 2 reserved")
	}
}

func TestMissionNeverConflictsWithItself(t *testing.T) {
	tb := newTable(t)
	path := []Step{step(2, 2, 0, 0), step(2, 2, 0, 1), step(3, 2, 0, 2)} // includes a wait
	if err := tb.ReservePath("A", path); err != nil {
		t.Fatal(err)
	}
	if err := tb.ReservePath("A", path); err != nil {
		t.Errorf("re-reserving own path failed: %v", err)
	}
	if got := len(tb.byMission["A"]); got != 3 {
		t.Errorf("byMission has %d entries, want 3 (no duplicates)", got)
	}
}

func TestRelease(t *testing.T) {
	tb := newTable(t)
	_ = tb.ReservePath("A", []Step{step(0, 0, 0, 0), step(0, 0, 0, 5)})
	_ = tb.ReservePath("B", []Step{step(20, 20, 0, 0)})
	tb.Release("A")
	if _, ok := tb.Holder(Cell{0, 0, 0}, 0); ok {
		t.Error("A's reservation survived Release")
	}
	if h, ok := tb.Holder(Cell{20, 20, 0}, 0); !ok || h != "B" {
		t.Error("Release touched B's reservation")
	}
	if err := tb.ReservePath("C", []Step{step(0, 0, 0, 0)}); err != nil {
		t.Errorf("released cell not reservable: %v", err)
	}
	tb.Release("A") // releasing twice, or an unknown mission, must be harmless
	tb.Release("nobody")
}

func TestReleaseFromKeepsThePast(t *testing.T) {
	tb := newTable(t)
	_ = tb.ReservePath("A", []Step{step(0, 0, 0, 0), step(0, 0, 0, 5), step(0, 0, 0, 9)})
	tb.ReleaseFrom("A", 5)
	if _, ok := tb.Holder(Cell{0, 0, 0}, 0); !ok {
		t.Error("slot 0 is before the cutoff and should be kept")
	}
	for _, s := range []Slot{5, 9} {
		if _, ok := tb.Holder(Cell{0, 0, 0}, s); ok {
			t.Errorf("slot %d should be released", s)
		}
	}
	if got := len(tb.byMission["A"]); got != 1 {
		t.Errorf("byMission has %d entries, want 1", got)
	}
	tb.ReleaseFrom("A", 0)
	if _, ok := tb.byMission["A"]; ok {
		t.Error("byMission entry should be gone once nothing is held")
	}
}
