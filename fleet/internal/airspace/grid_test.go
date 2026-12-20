package airspace

import "testing"

func TestCellOf(t *testing.T) {
	c := testCfg()
	tests := []struct {
		name    string
		x, y, z float64
		want    Cell
	}{
		{"origin on first layer", 0, 0, 30, Cell{0, 0, 0}},
		{"just below a cell edge", 9.99, 0, 30, Cell{0, 0, 0}},
		{"exactly on a cell edge belongs to the upper cell", 10, 10, 30, Cell{1, 1, 0}},
		{"just below zero is cell -1, not 0", -0.01, -0.01, 30, Cell{-1, -1, 0}},
		{"altitude snaps to nearest layer", 0, 0, 46, Cell{0, 0, 1}},
		{"altitude between layers goes to the closer one", 0, 0, 53, Cell{0, 0, 2}},
		{"exact tie goes to the lower layer", 0, 0, 52.5, Cell{0, 0, 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.CellOf(tc.x, tc.y, tc.z); got != tc.want {
				t.Errorf("CellOf(%v, %v, %v) = %v, want %v", tc.x, tc.y, tc.z, got, tc.want)
			}
		})
	}
}

// CellOf and Center must agree: the middle of a cell belongs to that cell.
func TestCenterThenCellOfRoundTrips(t *testing.T) {
	c := testCfg()
	for x := -3; x <= 3; x++ {
		for y := -3; y <= 3; y++ {
			for z := 0; z < len(c.LayerAltsM); z++ {
				cell := Cell{x, y, z}
				cx, cy, cz := c.Center(cell)
				if got := c.CellOf(cx, cy, cz); got != cell {
					t.Errorf("CellOf(Center(%v)) = %v", cell, got)
				}
			}
		}
	}
}

func TestSlotOf(t *testing.T) {
	c := testCfg()
	c2 := testCfg()
	c2.SlotLenS = 2
	tests := []struct {
		name string
		cfg  Config
		t    float64
		want Slot
	}{
		{"start of slot 0", c, 0, 0},
		{"just before slot 1", c, 0.99, 0},
		{"exactly at slot 1", c, 1.0, 1},
		{"2 s slots: t=5 is slot 2", c2, 5.0, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.SlotOf(tc.t); got != tc.want {
				t.Errorf("SlotOf(%v) = %d, want %d", tc.t, got, tc.want)
			}
		})
	}
}
