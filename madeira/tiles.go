package main

import (
	"github.com/kjkrol/gram/plugins/board"
	"github.com/kjkrol/gram/plugins/board/cell"
	"github.com/kjkrol/gram/render"
)

// ground is a kind of the island's cells, of its land or of its water
type ground struct {
	name string
	kind cell.Kind
}

var _ board.Tile = ground{}

var (
	dry = cell.Land | cell.Air
	wet = cell.Water | cell.Air
)

// a walker keeps to the pavements, crossing a carriageway where a crossing leads over it
var grounds = []ground{
	{name: LaneCell, kind: cell.Kind{Pace: 0.4, Allows: dry}},
	{name: PavementCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	{name: VergeCell, kind: cell.Kind{Pace: 0.6, Allows: dry}},
	{name: MiddleCell, kind: cell.Kind{Pace: 0.6, Allows: dry}},
	{name: SectorCell, kind: cell.Kind{Pace: 0.4, Allows: dry}},
	{name: IslandCell, kind: cell.Kind{Pace: 0.6, Allows: dry}},
	{name: BankCell, kind: cell.Kind{Pace: 0.5, Allows: dry}},
	{name: SeparatorCell, kind: cell.Kind{Pace: 0.6, Allows: dry}},
	{name: IsletCell, kind: cell.Kind{Pace: 0.6, Allows: dry}},
	{name: SquareCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	{name: PedestrianCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	{name: FootwayCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	{name: GreenCell, kind: cell.Kind{Pace: 0.6, Allows: dry}},
	{name: TrackCell, kind: cell.Kind{Pace: 0.8, Allows: dry}},
	{name: CrossingCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	{name: StepsCell, kind: cell.Kind{Pace: 0.5, Allows: dry}},
	{name: CarParkCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	{name: BuildingCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	{name: EarthCell, kind: cell.Kind{Pace: 0.4, Allows: dry, Sway: 0.35}},
	{name: SeaCell, kind: cell.Kind{Pace: 1, Allows: wet}},
	// a stream's water and a levada's, which the ground is drawn with and no cell is of
	{name: StreamCell, kind: cell.Kind{Pace: 0.2, Allows: dry | wet}.Paced(wet, 1)},
	{name: ChannelCell, kind: cell.Kind{Pace: 0.2, Allows: dry | wet}.Paced(wet, 1)},
	// the paved ground of the town's built-up blocks
	{name: YardCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	// a bridge's concrete and its guardrails' steel, which the ground is drawn with and no cell
	// is of
	{name: ConcreteCell, kind: cell.Kind{Pace: 1, Allows: dry}},
	{name: SteelCell, kind: cell.Kind{Pace: 1, Allows: dry}},
}

func (g ground) Define(b *board.Plugin) { b.Read(0).CellKinds().Define(g.name, g.kind) }

func (g ground) Look(a *board.Atlas, _ *board.Plugin) {
	a.Add(g.name, render.Solid(cellColors[g.name]))
}

func tiles() []board.Tile {
	all := make([]board.Tile, 0, len(grounds))
	for _, g := range grounds {
		all = append(all, g)
	}
	return all
}
