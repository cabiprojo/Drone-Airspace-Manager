package allocator

import "testing"

// 10 m/s, 0.1% battery per meter, 20% battery must be left over, depot at the origin.
func testCfg() Config {
	return Config{SpeedMps: 10, DrainPerM: 0.001, ReserveFrac: 0.2, Home: Point{0, 0, 0}}
}

func veh(id string, x float64, battery float64, idle bool) Vehicle {
	return Vehicle{ID: id, Pos: Point{x, 0, 0}, Battery: battery, Idle: idle}
}

func TestChoose(t *testing.T) {
	order := Order{ID: "o1", Priority: Routine, Dest: Point{50, 0, 0}}
	tests := []struct {
		name  string
		fleet []Vehicle
		want  string // "" means nobody qualifies
	}{
		{"picks the closest idle vehicle",
			[]Vehicle{veh("far", 100, 1, true), veh("near", 30, 1, true)}, "near"},
		{"skips a busy vehicle even if it is closest",
			[]Vehicle{veh("busy", 50, 1, false), veh("free", 100, 1, true)}, "free"},
		{"skips a vehicle without enough battery",
			// near is 20 m away, then 50 m home = 70 m = 0.07; 0.25-0.07 = 0.18 < 0.2 reserve
			[]Vehicle{veh("near", 30, 0.25, true), veh("far", 100, 1, true)}, "far"},
		{"nobody idle",
			[]Vehicle{veh("a", 30, 1, false), veh("b", 40, 1, false)}, ""},
		{"nobody has the battery",
			[]Vehicle{veh("a", 30, 0.1, true), veh("b", 40, 0.1, true)}, ""},
		{"empty fleet", nil, ""},
		{"equal distance goes to the lower ID, whatever the list order",
			[]Vehicle{veh("d2", 40, 1, true), veh("d1", 60, 1, true)}, "d1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := testCfg().Choose(order, tc.fleet)
			if tc.want == "" {
				if ok {
					t.Fatalf("chose %q, want nobody", got.ID)
				}
				return
			}
			if !ok || got.ID != tc.want {
				t.Errorf("chose %q (found=%v), want %q", got.ID, ok, tc.want)
			}
		})
	}
}

// The trip home must count. A drone at the depot, destination 150 m away:
// 300 m round trip = 0.30 of the battery. With 0.45 it would reach the
// destination (0.15 used) but not get home with the reserve intact.
func TestCanServeCountsTheReturnLeg(t *testing.T) {
	c := testCfg()
	dest := Point{150, 0, 0}
	if c.canServe(veh("a", 0, 0.45, true), dest) {
		t.Error("0.45 battery should not be enough for a 300 m round trip plus reserve")
	}
	if !c.canServe(veh("a", 0, 0.6, true), dest) {
		t.Error("0.6 battery should be enough")
	}
}

func TestEtaIsDistanceOverSpeed(t *testing.T) {
	if got := testCfg().etaS(Point{0, 0, 0}, Point{30, 40, 0}); got != 5 { // 50 m at 10 m/s
		t.Errorf("etaS = %v, want 5", got)
	}
}
