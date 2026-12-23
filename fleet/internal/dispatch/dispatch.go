package dispatch

import (
	"errors"

	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/airspace"
	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/allocator"
	"github.com/cabiprojo/Drone-Airspace-Manager/fleet/internal/planner"
)

// mission tracks one order form assignment to delivery
// in this version the mission ID is the order ID
type mission struct {
	order     allocator.Order
	vehicleID string
	route     []airspace.Step
}

// Dispatcher turns orders into missions
// it is the single owner of the reservation table, so use it from one goroutine only.
type Dispatcher struct {
	air      airspace.Config
	table    *airspace.Table
	planner  *planner.Planner
	alloc    allocator.Config
	backend  Backend
	queue    allocator.Queue
	vehicles map[string]allocator.Vehicle // latest known state of each vehicle
	missions map[string]*mission          // active missions by ID
	events   []Event
}

// New builds a dispatcher, or returns an error if a config is unusable
func New(air airspace.Config, plan planner.Config, alloc allocator.Config, b Backend) (*Dispatcher, error) {
	if alloc.SpeedMps <= 0 {
		return nil, errors.New("allocator speed must be positive")
	}
	table, err := airspace.NewTable(air)
	if err != nil {
		return nil, err
	}
	return &Dispatcher{
		air:      air,
		table:    table,
		planner:  planner.New(table, plan),
		alloc:    alloc,
		backend:  b,
		vehicles: make(map[string]allocator.Vehicle),
		missions: make(map[string]*mission),
	}, nil
}

// SubmitOrder puts an order in the queue
// it is assigned by a later call to Assign
func (d *Dispatcher) SubmitOrder(o allocator.Order, nowS float64) {
	d.queue.Add(o)
	d.emit(nowS, "QUEUED", "", o.ID, "")
}

func (d *Dispatcher) emit(tS float64, kind, vehicleID, missionID, detail string) {
	d.events = append(d.events, Event{TS: tS, Kind: kind, VehicleID: vehicleID, MissionID: missionID, Detail: detail})
}

// Events returns a copy of everything that has happened so far
func (d *Dispatcher) Events() []Event {
	return append([]Event(nil), d.events...)
}
