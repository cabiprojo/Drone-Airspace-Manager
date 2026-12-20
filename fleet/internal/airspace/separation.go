package airspace

import "math"

// Position is where a vehicle is, in ENU meters
type Position struct {
	ID      string
	X, Y, Z float64
}

// Pair is two vehicles that are two close
type Pair struct {
	A, B  string
	DistM float64
}

// Violations returns every pair of vehicles closer than minM meters
func Violations(ps []Position, minM float64) []Pair {
	var res []Pair
	for i := 0; i < len(ps); i++ {
		for j := i + 1; j < len(ps); j++ {
			d := math.Sqrt(math.Pow(ps[i].X-ps[j].X, 2) +
				math.Pow(ps[i].Y-ps[j].Y, 2) +
				math.Pow(ps[i].Z-ps[j].Z, 2))
			if d < minM {
				res = append(res, Pair{ps[i].ID, ps[j].ID, d})
			}
		}
	}
	return res
}
