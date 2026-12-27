package main

import (
	"github.com/kjkrol/gram/model"
	"github.com/kjkrol/gram/plugins/board/cell"
	"github.com/kjkrol/gram/plugins/buildings"
)

// housed is a house of a model: its kind, the building tag the map gives it, its model, what
// of the model besides its walls takes the wash, and whether it is washed as the modern blocks
type housed struct {
	kind, tag, model string
	limed            []string
	modern           bool
}

// houses are the kinds standing as models where one fits a building's outline (cmd/window)
var houses = []housed{
	{ElementarKind, ElementarTag, ElementarModel, []string{"chimney"}, false},
	{PescadorKind, PescadorTag, PescadorModel, nil, false},
	{AlpendreKind, AlpendreTag, AlpendreModel, []string{"chimney"}, false},
	{SobradoKind, SobradoTag, SobradoModel, []string{"chimney"}, false},
	{VendaKind, VendaTag, VendaModel, nil, false},
	{QuintaKind, QuintaTag, QuintaModel, []string{"tower"}, false},
	{MoradiaKind, MoradiaTag, MoradiaModel, nil, false},
	{PredioKind, PredioTag, PredioModel, nil, false},
	{ModernaKind, ModernaTag, ModernaModel, nil, true},
	{BlocoKind, BlocoTag, BlocoModel, nil, true},
}

// landmarksOf are the town's landmarks, each standing as a model made on its outline, far off
// too
var landmarksOf = []struct{ kind, model string }{
	{SeKind, SeModel},
	{PicoKind, PicoModel},
	{LourencoKind, LourencoModel},
	{TiagoKind, TiagoModel},
}

// how high over its foot a model stops being in the way, and the steps before its door climb
// at the most, metres
const (
	modelClear = 2
	doorsteps  = 2.5
)

// a building of the town, metres: a storey, a shed's, a window's bay along a wall, how much a
// roof rises over half the building's width (a pitch of some 27 degrees, the island's tiles)
const (
	storey     = 3
	shedStorey = 2.6
	// a shed's openings stand farther apart than a house's windows, under a lower roof
	shedBay   = 5
	shedPitch = 0.3
	bay       = 3
	pitch     = 0.5
)

// a bay of the walls set along an outline is as wide as its model was made (models/kit.py),
// and a flat roof's parapet stands so high over it, metres
const (
	kitBay  = 3.2
	parapet = 0.9
)

// bayOf is a bay's model: its render washed as its building, its panes glass
func bayOf(name string) model.Mesh {
	return mesh(name).Marked("lime").Glazed("glass")
}

// a door as wide and as tall as a house's, metres, joined to the pavement or the street so
// far before it, swinging in off the pavement
var houseDoor = cell.Gap{Width: 1.2, Height: 2.1}

// a shed's gate, metres, as wide as a cart
var shedGate = cell.Gap{Width: 2.4, Height: 2.2}

const doorReach = 2

// homes is the town's kinds of building, each as long, as wide and as high as the map tells its
// outline and storeys: lime-rendered houses washed white and pale under terracotta roofs, their
// doors and windows framed in basalt; the modern blocks paler under flat roofs; the sheds under
// low tiled roofs, a gate as wide as a cart and their openings framed alike; and the houses of
// models, each at its own metres.
type homes struct{}

var _ buildings.Figure = homes{}

func (homes) Define(p *buildings.Plugin) {
	house := func(roof buildings.Roof) buildings.Spec {
		return buildings.Spec{
			Storey: storey,
			Floors: 2,
			Walls:  limeColor,
			Washes: madeiran,
			Stone:  basaltColor,
			Tiles:  roofColor,
			Bay:    bay,
			Parts:  []buildings.Part{{Roof: roof, Pitch: pitch}},
			Door:   houseDoor,
			Reach:  doorReach,
			Inward: true,
		}
	}
	p.Types().Define(HippedKind, house(buildings.Hip))
	p.Types().Define(GabledKind, house(buildings.Gable))
	block := house(buildings.Flat)
	block.Washes, block.Stone, block.Tiles = modern, concreteColor, flatRoofColor
	p.Types().Define(FlatKind, block)
	for _, h := range houses {
		spec := buildings.Spec{
			Mesh: mesh(h.model).Marked(append([]string{"front", "back", "side"},
				h.limed...)...).Glazed("glass"),
			Clear:  modelClear,
			Stone:  basaltColor,
			Washes: madeiran,
			Reach:  doorReach,
			Inward: true,
			Stairs: doorsteps,
		}
		if h.modern {
			spec.Washes, spec.Stone = modern, concreteColor
		}
		p.Types().Define(h.kind, spec)
	}
	tenement := buildings.Spec{
		Storey: storey,
		Floors: 2,
		Walls:  limeColor,
		Washes: madeiran,
		Stone:  basaltColor,
		Tiles:  roofColor,
		Kit: buildings.Kit{
			Bay:    kitBay,
			Wall:   bayOf(WallBay),
			Ground: bayOf(GroundBay),
			Door:   bayOf(DoorBay),
			Roof:   buildings.Hip,
			Pitch:  pitch,
		},
	}
	p.Types().Define(TenementKind, tenement)
	slab := tenement
	slab.Washes, slab.Stone, slab.Tiles = modern, concreteColor, flatRoofColor
	slab.Kit = buildings.Kit{
		Bay:     kitBay,
		Wall:    bayOf(SlabWallBay),
		Ground:  bayOf(SlabGroundBay),
		Door:    bayOf(SlabDoorBay),
		Roof:    buildings.Flat,
		Parapet: parapet,
	}
	p.Types().Define(SlabKind, slab)
	for _, l := range landmarksOf {
		p.Types().Define(l.kind, buildings.Spec{
			Mesh:     mesh(l.model),
			Stone:    basaltColor,
			Landmark: true,
		})
	}
	p.Types().Define(ShedKind, buildings.Spec{
		Storey: shedStorey,
		Floors: 1,
		Walls:  limeColor,
		Washes: madeiran,
		Stone:  basaltColor,
		Tiles:  roofColor,
		Bay:    shedBay,
		Parts:  []buildings.Part{{Roof: buildings.Gable, Pitch: shedPitch}},
		Door:   shedGate,
		Reach:  doorReach,
	})
}
