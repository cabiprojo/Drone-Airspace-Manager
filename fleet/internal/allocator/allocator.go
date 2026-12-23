package allocator

import "math"

// emergencies go before routine orders
// values match the proto enum
type Priority int

const (
	Routine   Priority = 1
	Emergency Priority = 2
)

// Point is a position in local ENU meters
type Point struct{ X, Y, Z float64 }

// Order is one request to deliver something to a destination
type Order struct {
	ID       string
	Priority Priority
	Dest     Point
	CreatedS float64 // sim seconds when it arrived; used to order queue
}

// Vehicle is what the allocator needs to know about one drone
type Vehicle struct {
	ID      string
	Pos     Point
	Battery float64 // 0.0 to 1.0
	Idle    bool    // true if it has no mission
}

// Config holds the numbers the allocator uses to judge a trip
type Config struct {
	SpeedMps    float64 // cruise speed, meters per second
	DrainPerM   float64 // battery fraction used per meter flown
	ReserveFrac float64 // battery fraction that must be left over after the trip
	Home        Point   // where drones return to after a delivery
}

// dist is the straight-line distance between two points, in meters
func dist(a, b Point) float64 {
	dx, dy, dz := a.X-b.X, a.Y-b.Y, a.Z-b.Z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

// etaS estimates the seconds to fly from one point to another at cruise speed
func (c Config) etaS(from, to Point) float64 {
	return dist(from, to) / c.SpeedMps
}

// canServe reports whether v has enough battery to fly to dest, then fly home,
// and still have the reserve left over
func (c Config) canServe(v Vehicle, dest Point) bool {
	tripM := dist(v.Pos, dest) + dist(dest, c.Home)
	return v.Battery-tripM*c.DrainPerM >= c.ReserveFrac
}

// Choose returns the best vehicle for the order, and false if none qualifies
// best means idle, enough battery, and the lowest estimated time to the destination
// ties go to the lower vehicle ID so results are repeatable
func (c Config) Choose(o Order, vehicles []Vehicle) (Vehicle, bool) {
	var best Vehicle
	bestEta := math.Inf(1)
	found := false
	for _, v := range vehicles {
		if !v.Idle || !c.canServe(v, o.Dest) {
			continue
		}
		eta := c.etaS(v.Pos, o.Dest)
		if eta < bestEta || (eta == bestEta && v.ID < best.ID) {
			best, bestEta, found = v, eta, true
		}
	}
	return best, found
}
