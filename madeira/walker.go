package main

import (
	"image/color"
	"math"

	"github.com/kjkrol/aabbworld/geom"
	"github.com/kjkrol/ceremony/comp"
	"github.com/kjkrol/gram/entity/kind"
	"github.com/kjkrol/gram/plugins/board"
	"github.com/kjkrol/gram/plugins/board/cell"
	"github.com/kjkrol/gram/plugins/board/unit"
	"github.com/kjkrol/gram/plugins/gravity"
	"github.com/kjkrol/gram/plugins/motion/steering"
	"github.com/kjkrol/gram/plugins/selection"
	"github.com/kjkrol/gram/plugins/world"
)

// a walker as a man, metres: as tall as he stands in his hat, as wide across the shoulders, his
// eyes' height, his walk, how many times faster he runs and how high he leaps
const (
	walkerTall   = 1.8
	walkerWide   = 0.6
	walkerEyes   = 1.7
	walkerSpeed  = 1.4
	walkerSprint = 4
	walkerLeap   = 0.5
)

// the walker's model stands 1.7 m in its hat, and its walk clip covers two steps of 1.4 m going
// round once, in its own metres
const (
	modelTall   = 1.7
	modelStride = 1.4
)

var walkerColor = color.RGBA{R: 230, G: 80, B: 80, A: 255}

type unitRow struct {
	Start cell.ID `yaml:"start"`
	// At is where in its start it stands as it is made, metres
	At geom.Vec `yaml:"at"`
}

// walker goes where he is sent along the island's streets and, ridden, where WSAD lead him: the
// square game's man, as big as a man.
type walker struct{}

var _ board.Figure = walker{}

func (walker) Define(b *board.Plugin) {
	shape := board.Shape{Size: walkerWide, Height: walkerTall}
	units := board.NewUnits[unitRow](b, shape, func(u unitRow) geom.Vec {
		if u.At != (geom.Vec{}) {
			return u.At
		}
		return b.Read(0).Board().CellCenter(u.Start)
	})
	profile := steering.Steering{
		MaxSpeed: walkerSpeed,
		Sprint:   walkerSprint,
		Accel:    walkerSpeed * 2,
		Brake:    walkerSpeed * 4,
		V0:       walkerSpeed / 2,
		TurnRate: 0.15,
	}
	units.Define(WalkerKind, unit.Mover{Domain: cell.Land}, profile,
		comp.Const(world.Velocity{Dir: geom.NewVec(1, 0)}),
		comp.Const(gravity.Body{Leap: walkerLeap}),
		// his eyes as wide as a man's, 72 degrees across and 50 up and down
		comp.Const(world.Eye{
			Height:   walkerEyes,
			Angle:    72 * math.Pi / 180,
			Vertical: 50 * math.Pi / 180,
		}))
}

func (walker) Look(a *world.Atlas, w *world.Plugin) {
	grown := float32(walkerTall / modelTall)
	man := kind.Named[unitRow](w.Kinds(), WalkerKind)
	a.AddMesh(man, modelPx, mesh(WalkerModel).Scaled(grown)).
		Clip(WalkClip).WhileMoving().Striding(modelStride * grown).
		Uncovered().
		Styled(selection.Highlight{Line: walkerColor, Width: 2})
}
