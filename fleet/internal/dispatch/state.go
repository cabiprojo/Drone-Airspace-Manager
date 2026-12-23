package dispatch

import "github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/allocator"

// Mode is what a vehicle says it is doing, mirroring VehicleMode in the proto
type Mode int

const (
	ModeUnspecified Mode = iota
	ModeIdle
	ModeTakeoff
	ModeEnRoute
	ModeHold
	ModeApproach
	ModePrecisionLand
	ModeLanded
	ModeReturnHome
	ModeFailed
)

// VehicleState is one status report from a backend.
type VehicleState struct {
	ID        string
	Pos       allocator.Point
	Battery   float64 // 0.0 to 1.0
	Mode      Mode
	MissionID string // empty when the vehicle has no mission
	Healthy   bool
}

// OnState records a status report, and finishes a mission if the vehicle has landed
func (d *Dispatcher) OnState(s VehicleState, nowS float64) {
	d.vehicles[s.ID] = allocator.Vehicle{
		ID:      s.ID,
		Pos:     s.Pos,
		Battery: s.Battery,
		// Idle only if the vehicle says so AND we have not just given it a mission
		Idle: s.Healthy && s.Mode == ModeIdle && !d.hasMission(s.ID),
	}

	m, ok := d.missions[s.MissionID]
	if ok && m.vehicleID == s.ID && s.Mode == ModeLanded {
		d.table.Release(m.order.ID)
		delete(d.missions, m.order.ID)
		d.emit(nowS, "DELIVERED", s.ID, m.order.ID, "")
	}
}

// hasMission reports whether dispatch has an active mission for this vehicle
func (d *Dispatcher) hasMission(vehicleID string) bool {
	for _, m := range d.missions {
		if m.vehicleID == vehicleID {
			return true
		}
	}
	return false
}
