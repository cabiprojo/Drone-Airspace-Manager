package dispatch

import (
	"errors"
	"testing"

	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/airspace"
	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/allocator"
	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/planner"
)

// fakeBackend records what dispatch sends it, and can be told to refuse.
type fakeBackend struct {
	assigned []assignCall
	err      error
}

type assignCall struct {
	vehicleID string
	mission   Mission
}

func (f *fakeBackend) Assign(id string, m Mission) error {
	if f.err != nil {
		return f.err
	}
	f.assigned = append(f.assigned, assignCall{id, m})
	return nil
}
func (f *fakeBackend) Hold(string, allocator.Point, float64) error { return nil }
func (f *fakeBackend) Reroute(string, []Waypoint) error            { return nil }
func (f *fakeBackend) ReturnHome(string, Mission) error            { return nil }

func newDispatcher(t *testing.T) (*Dispatcher, *fakeBackend) {
	t.Helper()
	fb := &fakeBackend{}
	air := airspace.Config{CellSizeM: 10, LayerAltsM: []float64{30, 45, 60}, SlotLenS: 1, MinSeparationM: 10}
	alloc := allocator.Config{SpeedMps: 10, DrainPerM: 0.001, ReserveFrac: 0.2, Home: allocator.Point{}}
	d, err := New(air, planner.Config{MaxSlots: 60}, alloc, fb)
	if err != nil {
		t.Fatal(err)
	}
	return d, fb
}

// idleAt reports a healthy idle vehicle with a full battery at (x, 5, z).
func idleAt(id string, x, z float64) VehicleState {
	return VehicleState{ID: id, Pos: allocator.Point{X: x, Y: 5, Z: z}, Battery: 1, Mode: ModeIdle, Healthy: true}
}

func order(id string, p allocator.Priority, createdS, destX float64) allocator.Order {
	return allocator.Order{ID: id, Priority: p, Dest: allocator.Point{X: destX, Y: 5, Z: 0}, CreatedS: createdS}
}

func kinds(es []Event) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Kind)
	}
	return out
}

func TestAssignSendsARouteToTheVehicle(t *testing.T) {
	d, fb := newDispatcher(t)
	d.OnState(idleAt("v1", 5, 30), 0)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.Assign(2.5) // mid-slot on purpose

	if len(fb.assigned) != 1 || fb.assigned[0].vehicleID != "v1" {
		t.Fatalf("assigned = %+v, want one call to v1", fb.assigned)
	}
	m := fb.assigned[0].mission
	first, last := m.Route[0], m.Route[len(m.Route)-1]
	if first.Pos != (allocator.Point{X: 5, Y: 5, Z: 30}) {
		t.Errorf("route starts at %+v, want the centre of the vehicle's cell", first.Pos)
	}
	if last.Pos != (allocator.Point{X: 45, Y: 5, Z: 30}) {
		t.Errorf("route ends at %+v, want the centre of the destination cell", last.Pos)
	}
	if m.Target != (allocator.Point{X: 45, Y: 5, Z: 0}) {
		t.Errorf("target = %+v, want the exact destination", m.Target)
	}
	if first.EtaS < 2.5 {
		t.Errorf("first waypoint is at %v, in the past (now = 2.5)", first.EtaS)
	}
	for i := 1; i < len(m.Route); i++ {
		if m.Route[i].EtaS <= m.Route[i-1].EtaS {
			t.Errorf("waypoint times not increasing: %+v", m.Route)
		}
	}
	if d.queue.Len() != 0 {
		t.Error("assigned order is still in the queue")
	}
	if got := kinds(d.Events()); len(got) != 2 || got[0] != "QUEUED" || got[1] != "ASSIGNED" {
		t.Errorf("events = %v, want [QUEUED ASSIGNED]", got)
	}
}

// A vehicle flying on a higher layer must still be able to take a ground destination.
func TestAssignWorksFromAnyFlightLayer(t *testing.T) {
	d, fb := newDispatcher(t)
	d.OnState(idleAt("v1", 5, 45), 0)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.Assign(0)
	if len(fb.assigned) != 1 {
		t.Fatal("order was not assigned to a vehicle on layer 1")
	}
}

func TestAssignPicksTheNearestVehicle(t *testing.T) {
	d, fb := newDispatcher(t)
	d.OnState(idleAt("far", 205, 30), 0)
	d.OnState(idleAt("near", 55, 30), 0)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.Assign(0)
	if len(fb.assigned) != 1 || fb.assigned[0].vehicleID != "near" {
		t.Errorf("assigned = %+v, want near", fb.assigned)
	}
}

func TestOrderWaitsUntilAVehicleIsFree(t *testing.T) {
	d, fb := newDispatcher(t)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.Assign(0)
	if len(fb.assigned) != 0 || d.queue.Len() != 1 {
		t.Fatal("with no vehicles the order should wait in the queue")
	}
	d.OnState(idleAt("v1", 5, 30), 1)
	d.Assign(1)
	if len(fb.assigned) != 1 {
		t.Error("order was not assigned once a vehicle became free")
	}
}

func TestVehicleIsNotAssignedTwice(t *testing.T) {
	d, fb := newDispatcher(t)
	d.OnState(idleAt("v1", 5, 30), 0)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.SubmitOrder(order("o2", allocator.Routine, 1, 65), 1)
	d.Assign(1) // o1 goes to v1, o2 has to wait

	// Much later, with no new report: v1 must still count as busy. (The table would
	// not stop this assignment by itself, because o1's route is over by slot 20.)
	d.Assign(20)
	if len(fb.assigned) != 1 {
		t.Fatalf("%d assignments after a plain retry, want 1", len(fb.assigned))
	}

	// The backend has not caught up and still reports the vehicle as idle.
	d.OnState(idleAt("v1", 5, 30), 21)
	d.Assign(21)
	if len(fb.assigned) != 1 {
		t.Errorf("%d assignments after a stale idle report, want 1", len(fb.assigned))
	}
	if d.queue.Len() != 1 {
		t.Errorf("queue length %d, want the second order still waiting", d.queue.Len())
	}
}

func TestEmergencyGetsTheOnlyVehicleBeforeAnOlderRoutineOrder(t *testing.T) {
	d, fb := newDispatcher(t)
	d.OnState(idleAt("v1", 5, 30), 0)
	d.SubmitOrder(order("routine", allocator.Routine, 0, 45), 0)
	d.SubmitOrder(order("emergency", allocator.Emergency, 5, 65), 5)
	d.Assign(5)
	if len(fb.assigned) != 1 || fb.assigned[0].mission.ID != "emergency" {
		t.Errorf("assigned = %+v, want the emergency order", fb.assigned)
	}
}

func TestBackendRefusalGivesTheAirspaceBack(t *testing.T) {
	d, fb := newDispatcher(t)
	fb.err = errors.New("vehicle busy")
	d.OnState(idleAt("v1", 5, 30), 0)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.Assign(0)

	if d.queue.Len() != 1 || len(d.missions) != 0 {
		t.Error("a refused order must stay queued with no active mission")
	}
	if got := kinds(d.Events()); got[len(got)-1] != "ASSIGN_FAILED" {
		t.Errorf("events = %v, want to end with ASSIGN_FAILED", got)
	}
	// Nothing may stay reserved along the route that was planned (cells 0..4, slots 0..4).
	for x := 0; x <= 4; x++ {
		if h, ok := d.table.Holder(airspace.Cell{X: x, Y: 0, Z: 0}, airspace.Slot(x)); ok {
			t.Errorf("cell %d still held by %q after the backend refused", x, h)
		}
	}
	// And the order can still be served once the backend recovers.
	fb.err = nil
	d.Assign(1)
	if len(fb.assigned) != 1 {
		t.Error("order was not assigned after the backend recovered")
	}
}

func TestLandingCompletesTheMissionAndFreesTheAirspace(t *testing.T) {
	d, fb := newDispatcher(t)
	d.OnState(idleAt("v1", 5, 30), 0)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.Assign(0)
	if len(fb.assigned) != 1 {
		t.Fatal("setup: not assigned")
	}
	landed := VehicleState{ID: "v1", Pos: allocator.Point{X: 45, Y: 5, Z: 0}, Battery: 0.9,
		Mode: ModeLanded, MissionID: "o1", Healthy: true}
	d.OnState(landed, 6)

	if len(d.missions) != 0 {
		t.Error("mission still active after landing")
	}
	if _, ok := d.table.Holder(airspace.Cell{X: 4, Y: 0, Z: 0}, 4); ok {
		t.Error("destination cell still reserved after landing")
	}
	if got := kinds(d.Events()); got[len(got)-1] != "DELIVERED" {
		t.Errorf("events = %v, want to end with DELIVERED", got)
	}
}

func TestLandingReportFromAnotherVehicleIsIgnored(t *testing.T) {
	d, _ := newDispatcher(t)
	d.OnState(idleAt("v1", 5, 30), 0)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.Assign(0)
	d.OnState(VehicleState{ID: "other", Mode: ModeLanded, MissionID: "o1", Healthy: true}, 6)
	if len(d.missions) != 1 {
		t.Error("a report from the wrong vehicle completed the mission")
	}
}

func TestUnhealthyVehicleGetsNoWork(t *testing.T) {
	d, fb := newDispatcher(t)
	s := idleAt("v1", 5, 30)
	s.Healthy = false
	d.OnState(s, 0)
	d.SubmitOrder(order("o1", allocator.Routine, 0, 45), 0)
	d.Assign(0)
	if len(fb.assigned) != 0 {
		t.Error("an unhealthy vehicle was given a mission")
	}
}

func TestRoutesSentToBackendsKeepSeparation(t *testing.T) {
	d, fb := newDispatcher(t)
	at := func(id string, x, y float64) VehicleState {
		s := idleAt(id, x, 30)
		s.Pos.Y = y
		return s
	}
	to := func(id string, createdS, x, y float64) allocator.Order {
		return allocator.Order{ID: id, Priority: allocator.Routine, CreatedS: createdS, Dest: allocator.Point{X: x, Y: y}}
	}
	// v1 flies east along y=45, v2 flies north along x=45. Left alone they
	// would be in cell (4,4) at the same slot. Each is assigned while it is
	// the only idle vehicle, so we know which route belongs to whom.
	d.OnState(at("v1", 5, 45), 0)
	d.SubmitOrder(to("o1", 0, 85, 45), 0)
	d.Assign(0)
	d.OnState(at("v2", 45, 5), 0)
	d.SubmitOrder(to("o2", 0, 45, 85), 0)
	d.Assign(0)

	if len(fb.assigned) != 2 || fb.assigned[0].vehicleID != "v1" || fb.assigned[1].vehicleID != "v2" {
		t.Fatalf("assigned = %+v, want v1 then v2", fb.assigned)
	}
	second := fb.assigned[1].mission.Route
	if last := second[len(second)-1]; last.EtaS <= 8 {
		t.Errorf("second route arrives at %v, no later than a straight flight; it was not held back", last.EtaS)
	}
	bySlot := map[int][]airspace.Position{}
	for _, call := range fb.assigned {
		for _, w := range call.mission.Route {
			slot := int(w.EtaS / d.air.SlotLenS)
			bySlot[slot] = append(bySlot[slot],
				airspace.Position{ID: call.vehicleID, X: w.Pos.X, Y: w.Pos.Y, Z: w.Pos.Z})
		}
	}
	for slot, ps := range bySlot {
		if v := airspace.Violations(ps, d.air.MinSeparationM); len(v) > 0 {
			t.Fatalf("slot %d: vehicles too close: %+v", slot, v)
		}
	}
}

func TestNewRejectsBadConfigs(t *testing.T) {
	air := airspace.Config{CellSizeM: 10, LayerAltsM: []float64{30}, SlotLenS: 1, MinSeparationM: 10}
	good := allocator.Config{SpeedMps: 10, DrainPerM: 0.001, ReserveFrac: 0.2}
	tests := []struct {
		name  string
		air   airspace.Config
		alloc allocator.Config
	}{
		{"zero speed", air, allocator.Config{DrainPerM: 0.001, ReserveFrac: 0.2}},
		{"invalid airspace", airspace.Config{}, good},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(tc.air, planner.Config{MaxSlots: 10}, tc.alloc, &fakeBackend{}); err == nil {
				t.Error("New accepted a bad config")
			}
		})
	}
	if _, err := New(air, planner.Config{MaxSlots: 10}, good, &fakeBackend{}); err != nil {
		t.Errorf("New rejected a good config: %v", err)
	}
}
