package dispatch

import "github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/allocator"

// Waypoint is a position and the time a vehicle should be there
type Waypoint struct {
	Pos  allocator.Point
	EtaS float64 // planned arrival, sim seconds
}

// Mission is what a backend is asked to fly
type Mission struct {
	ID       string
	Priority allocator.Priority
	Route    []Waypoint
	Target   allocator.Point
}

// Backend is everything dispatch needs from a simulator
// the fast sim and the PX4 bridge both provide it
// Dispatch never knows which one it is taking
type Backend interface {
	Assign(vehicleID string, m Mission) error
	Hold(vehicleID string, pos allocator.Point, untilS float64) error
	Reroute(vehicleID string, route []Waypoint) error
	ReturnHome(vehicleID string, m Mission) error
}

// Event is one thing that happened, for the harness and logs to read
type Event struct {
	TS        float64 // sim seconds
	Kind      string  // ASSIGNED, DELIVERED, PREEMPTED, REROUTED, FAILED, CONFLICT, ...
	VehicleID string
	MissionID string
	Detail    string
}
