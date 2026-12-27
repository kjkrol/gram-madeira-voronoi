package main

import (
	"math"

	"github.com/kjkrol/gram/plugins/board/cell"
)

// madeira is how the island is walked: a walker climbs or descends slopes up to 1 in 1, the
// slope slowing him as Tobler says, and what flies goes over everything
type madeira struct{ cell.Hiking }

var _ cell.Mobility = madeira{}

// the steepest slope a walker takes, rise over run
const walkerClimb = 1.0

func (m madeira) Pace(s cell.Step) float64 {
	if s.Domain&m.Free == 0 && math.Abs(s.Slope) > walkerClimb {
		return 0
	}
	return m.Hiking.Pace(s)
}
