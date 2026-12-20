package airspace

import "fmt"

// key is one cell at one moment: the unit that can be reserved
type key struct {
	Cell Cell
	Slot Slot
}

// Step is one (cell, time slot) a mission wants to occupy
type Step struct {
	Cell Cell
	Slot Slot
}

// Table records which mission holds which cell at which time
type Table struct {
	cfg       Config
	holders   map[key]string   // (cell, slot) -> mission id
	byMission map[string][]key // mission id -> everything it holds
}

// NewTable returns an empty table, or an error if config is invalid
func NewTable(cfg Config) (*Table, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Table{
		cfg:       cfg,
		holders:   make(map[key]string),
		byMission: make(map[string][]key),
	}, nil
}

// Conflict says which mission is in the way and where
type Conflict struct {
	Holder string
	Cell   Cell
	Slot   Slot
}

func (c *Conflict) Error() string {
	return fmt.Sprintf("conflict with %q at cell %v slot %d", c.Holder, c.Cell, c.Slot)
}

// Check returns a Conflict if mission cannot occupy st, or nil if it can
// A mission never conflicts with itself
func (t *Table) Check(mission string, st Step) *Conflict {
	b := t.cfg.BufferCells()
	for dx := -b; dx <= b; dx++ {
		for dy := -b; dy <= b; dy++ {
			c := Cell{st.Cell.X + dx, st.Cell.Y + dy, st.Cell.Z}
			if h, ok := t.holders[key{c, st.Slot}]; ok && h != mission {
				return &Conflict{Holder: h, Cell: c, Slot: st.Slot}
			}
		}
	}
	return nil
}

// ReservePath reserves every step in path for mission, or none of them
func (t *Table) ReservePath(mission string, path []Step) error {
	// Pass 1: check every step. Change nothing.
	for _, st := range path {
		if c := t.Check(mission, st); c != nil {
			return c
		}
	}
	// Pass 2: everything is free, so commit
	for _, st := range path {
		k := key{st.Cell, st.Slot}
		if _, already := t.holders[k]; already {
			continue // already ours (e.g. a replan restarts at the current cell); skip so byMission has no duplicates
		}
		t.holders[k] = mission
		t.byMission[mission] = append(t.byMission[mission], k)
	}
	return nil
}

// Release frees everything the mission holds
func (t *Table) Release(mission string) {
	for _, k := range t.byMission[mission] {
		delete(t.holders, k)
	}
	delete(t.byMission, mission)
}

// ReleaseFrom frees the mission's reservations at slot >= from, and keeps earlier ones
func (t *Table) ReleaseFrom(mission string, from Slot) {
	var kept []key
	for _, k := range t.byMission[mission] {
		if k.Slot >= from {
			delete(t.holders, k)
		} else {
			kept = append(kept, k)
		}
	}
	if len(kept) == 0 {
		delete(t.byMission, mission)
	} else {
		t.byMission[mission] = kept
	}
}

// Holder returns the mission holding exactly this cell-time, if any
func (t *Table) Holder(c Cell, s Slot) (string, bool) {
	m, ok := t.holders[key{c, s}]
	return m, ok
}
