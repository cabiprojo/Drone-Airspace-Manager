package airspace

import (
	"errors"
	"math"
)

// holds every tunable number for the airspace model
type Config struct {
	CellSizeM      float64   // horizontal cell edge length
	LayerAltsM     []float64 // altitude of each layer, ascending
	SlotLenS       float64   // length of one time slot
	MinSeparationM float64   // min allowed distance between two vehicles
}

// BufferCells is how many cells around a reserved cell are off limits to other missions
func (c Config) BufferCells() int {
	return int(math.Ceil(c.MinSeparationM / c.CellSizeM))
}

// Validate rejects configs that would silently break the safety guarantee
func (c Config) Validate() error {
	if c.CellSizeM <= 0 || c.SlotLenS <= 0 || c.MinSeparationM <= 0 {
		return errors.New("cell size, slot length and min separation must be positive")
	}
	if len(c.LayerAltsM) == 0 {
		return errors.New("need at least one altitude layer")
	}
	for i := 1; i < len(c.LayerAltsM); i++ {
		if c.LayerAltsM[i]-c.LayerAltsM[i-1] < c.MinSeparationM {
			return errors.New("altitude layers closer together than min separation")
		}
	}
	return nil
}
