package airspace

import "math"

// Cell is one box of airspace
// X and Y are grid indexes, Z is a layer index
type Cell struct{ X, Y, Z int }

// Slot is a discrete time step index
type Slot int

// CellOf returns the cell containing the point (x, y) at altitude z
func (c Config) CellOf(x, y, z float64) Cell {
	best, bestDist := 0, math.Inf(1)
	for i, alt := range c.LayerAltsM {
		if d := math.Abs(z - alt); d < bestDist {
			best, bestDist = i, d
		}
	}
	return Cell{
		X: int(math.Floor(x / c.CellSizeM)),
		Y: int(math.Floor(y / c.CellSizeM)),
		Z: best,
	}
}

// Center returns the ENU (east, north, up) position at the middle of a cell
func (c Config) Center(cell Cell) (x, y, z float64) {
	return (float64(cell.X) + 0.5) * c.CellSizeM, (float64(cell.Y) + 0.5) * c.CellSizeM, c.LayerAltsM[cell.Z]
}

// SlotOf returns the time slot that contains time tS (sim seconds)
func (c Config) SlotOf(tS float64) Slot {
	return Slot(math.Floor(tS / c.SlotLenS))
}
