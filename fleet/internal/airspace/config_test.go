package airspace

import "testing"

// testCfg is the config most tests use: 10 m cells, three layers 15 m apart,
// 1 s slots, 10 m minimum separation (so the buffer is 1 cell).
func testCfg() Config {
	return Config{
		CellSizeM:      10,
		LayerAltsM:     []float64{30, 45, 60},
		SlotLenS:       1,
		MinSeparationM: 10,
	}
}

func TestBufferCells(t *testing.T) {
	tests := []struct {
		name     string
		cellSize float64
		minSep   float64
		want     int
	}{
		{"separation equals cell size", 10, 10, 1},
		{"separation 1.5 cells rounds up", 10, 15, 2},
		{"separation under one cell still needs 1", 10, 5, 1},
		{"exact multiple does not round up", 10, 20, 2},
		{"small cells need a wider buffer", 5, 10, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{CellSizeM: tc.cellSize, MinSeparationM: tc.minSep}
			if got := c.BufferCells(); got != tc.want {
				t.Errorf("BufferCells() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{"valid config", func(c *Config) {}, false},
		{"zero cell size", func(c *Config) { c.CellSizeM = 0 }, true},
		{"negative slot length", func(c *Config) { c.SlotLenS = -1 }, true},
		{"zero min separation", func(c *Config) { c.MinSeparationM = 0 }, true},
		{"no layers", func(c *Config) { c.LayerAltsM = nil }, true},
		{"layers closer than min separation", func(c *Config) { c.LayerAltsM = []float64{30, 35} }, true},
		{"layers exactly min separation apart", func(c *Config) { c.LayerAltsM = []float64{30, 40} }, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := testCfg()
			tc.mutate(&c)
			if err := c.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
