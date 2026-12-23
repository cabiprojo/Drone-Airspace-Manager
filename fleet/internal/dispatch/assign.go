package dispatch

import (
	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/airspace"
	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/allocator"
)

// Assign tries to give every waiting order to a vehicle, emergencies first
// an order that cannot be served right now stays in the queue and is tried again on next call
func (d *Dispatcher) Assign(nowS float64) {
	for _, o := range d.queue.Orders() {
		// a copy, so removing inside loop is safe
		d.tryAssign(o, nowS)
	}
}

func (d *Dispatcher) tryAssign(o allocator.Order, nowS float64) bool {
	v, ok := d.alloc.Choose(o, d.fleet())
	if !ok {
		return false // nobody idle, or nobody with enough battery
	}

	start := d.air.CellOf(v.Pos.X, v.Pos.Y, v.Pos.Z)
	goal := d.air.CellOf(o.Dest.X, o.Dest.Y, o.Dest.Z)
	goal.Z = start.Z // single-layer version: fly everything at the vehicle's layer
	path, err := d.planner.Plan(o.ID, start, goal, d.air.SlotOf(nowS))
	if err != nil {
		return false // no route right now; try again next call
	}

	// Reserve first, then tell the backend.
	if err := d.table.ReservePath(o.ID, path); err != nil {
		return false
	}
	m := Mission{ID: o.ID, Priority: o.Priority, Route: d.waypoints(path, nowS), Target: o.Dest}
	if err := d.backend.Assign(v.ID, m); err != nil {
		d.table.Release(o.ID) // backend refused: give the airspace back
		d.emit(nowS, "ASSIGN_FAILED", v.ID, o.ID, err.Error())
		return false
	}

	d.queue.Remove(o.ID)
	d.missions[o.ID] = &mission{order: o, vehicleID: v.ID, route: path}
	v.Idle = false
	d.vehicles[v.ID] = v
	d.emit(nowS, "ASSIGNED", v.ID, o.ID, "")
	return true
}

// fleet returns the latest known state of every vehicle
func (d *Dispatcher) fleet() []allocator.Vehicle {
	out := make([]allocator.Vehicle, 0, len(d.vehicles))
	for _, v := range d.vehicles {
		out = append(out, v)
	}
	return out
}

// waypoints turns a planned route into positions and times for a backend
func (d *Dispatcher) waypoints(path []airspace.Step, nowS float64) []Waypoint {
	wps := make([]Waypoint, len(path))
	for i, st := range path {
		x, y, z := d.air.Center(st.Cell)
		wps[i] = Waypoint{
			Pos:  allocator.Point{X: x, Y: y, Z: z},
			EtaS: max(nowS, float64(st.Slot)*d.air.SlotLenS),
		}
	}
	return wps
}
