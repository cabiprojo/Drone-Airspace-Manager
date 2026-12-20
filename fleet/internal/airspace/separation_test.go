package airspace

import (
	"math"
	"math/rand"
	"testing"
)

func TestViolations(t *testing.T) {
	tests := []struct {
		name string
		ps   []Position
		min  float64
		want int
	}{
		{"3-4-5 triangle is 5 m apart", []Position{{"a", 0, 0, 30}, {"b", 3, 4, 30}}, 10, 1},
		{"far apart", []Position{{"a", 0, 0, 30}, {"b", 100, 0, 30}}, 10, 0},
		{"exactly at the minimum is allowed", []Position{{"a", 0, 0, 30}, {"b", 10, 0, 30}}, 10, 0},
		{"vertical distance counts", []Position{{"a", 0, 0, 30}, {"b", 0, 0, 35}}, 10, 1},
		{"one vehicle", []Position{{"a", 0, 0, 30}}, 10, 0},
		{"three vehicles, one close pair", []Position{{"a", 0, 0, 30}, {"b", 1, 0, 30}, {"c", 50, 0, 30}}, 10, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Violations(tc.ps, tc.min); len(got) != tc.want {
				t.Errorf("got %d violations %+v, want %d", len(got), got, tc.want)
			}
		})
	}
}

func TestViolationsReportsDistanceAndIDs(t *testing.T) {
	v := Violations([]Position{{"a", 0, 0, 30}, {"b", 3, 4, 30}}, 10)
	if len(v) != 1 || v[0].A != "a" || v[0].B != "b" || math.Abs(v[0].DistM-5) > 1e-9 {
		t.Errorf("got %+v", v)
	}
}

// The key safety test. If the table accepts two reservations, then drones
// anywhere inside those cells must really be at least MinSeparationM apart.
// This would fail if BufferCells rounded down, or Check skipped the buffer.
func TestAcceptedReservationsGuaranteeRealSeparation(t *testing.T) {
	cfg := testCfg()
	rng := rand.New(rand.NewSource(1))
	accepted := 0
	for n := 0; n < 20000; n++ {
		tb, _ := NewTable(cfg)
		a := step(rng.Intn(6), rng.Intn(6), rng.Intn(3), 0)
		b := step(rng.Intn(6), rng.Intn(6), rng.Intn(3), 0)
		_ = tb.ReservePath("A", []Step{a})
		if tb.ReservePath("B", []Step{b}) != nil {
			continue
		}
		accepted++
		place := func(s Step, id string) Position {
			x, y, z := cfg.Center(s.Cell)
			// anywhere inside the cell, not just the middle
			return Position{id,
				x + (rng.Float64()-0.5)*cfg.CellSizeM,
				y + (rng.Float64()-0.5)*cfg.CellSizeM,
				z}
		}
		pa, pb := place(a, "A"), place(b, "B")
		if v := Violations([]Position{pa, pb}, cfg.MinSeparationM); len(v) > 0 {
			t.Fatalf("table accepted %v and %v but real distance is %.2f m < %.0f m",
				a, b, v[0].DistM, cfg.MinSeparationM)
		}
	}
	if accepted == 0 {
		t.Fatal("test never exercised an accepted pair")
	}
}
