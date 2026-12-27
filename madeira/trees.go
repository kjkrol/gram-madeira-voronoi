package main

import (
	"image/color"
	"math"

	"github.com/kjkrol/aabbworld/geom"
	"github.com/kjkrol/aabbworld/plane"
	"github.com/kjkrol/ceremony"
	"github.com/kjkrol/ceremony/comp"
	"github.com/kjkrol/gram/entity/kind"
	"github.com/kjkrol/gram/lod"
	"github.com/kjkrol/gram/model"
	"github.com/kjkrol/gram/plugins/forest"
	"github.com/kjkrol/gram/plugins/light"
	"github.com/kjkrol/gram/plugins/roads"
	"github.com/kjkrol/gram/plugins/world"
)

// greenery is the town's trees and flowers: jacarandas, planes and palms on the lawn along its
// pavements, none on a pavement itself; on its roads' green, their verges, the land between
// their kerbs and the islands of their junctions, the same over hydrangeas and strelitzias; on
// its open ground, the gardens and the slopes, laurels, bananas, palms, dragon trees and
// araucarias over bougainvilleas. Each is a field over the whole window, planted sector by
// sector as it comes near, on the cells of its kinds alone and off every building.
type greenery struct {
	// the light its trees' shadows are baked by
	light *light.Plugin
}

var (
	_ forest.Figure = greenery{}
	_ forest.Ruled  = greenery{}
)

// fieldRow is a field of the board's file: the rectangle its trees stand over, its corners in
// metres
type fieldRow struct {
	From geom.Vec `yaml:"from"`
	To   geom.Vec `yaml:"to"`
}

// the side of the box a field's own entity stands in, at the middle of its rectangle
const fieldSide = 16

// how many trees and flowers a hectare of the lawn along a pavement, of a road's green and of
// the open ground takes: the lawn's a tree every dozen metres of its narrow strip
const (
	avenuePerHectare = 1000
	streetPerHectare = 420
	gardenPerHectare = 260
)

// how high over the sea the ground is before anything grows on it, and how far off a wall or
// a kerb a trunk stands, metres
const (
	overSea   = 1
	treeClear = 0.8
)

// how far off a pavement a street's tree stands on the lawn along it at the most, metres
const avenueNear = 1.6

func (greenery) Rules(p *forest.Plugin) {
	p.Stands().Define(AvenueRole, forest.Stand{
		Cells:      []string{YardCell, EarthCell},
		Beside:     []string{PavementCell},
		Near:       avenueNear,
		PerHectare: avenuePerHectare,
		Jitter:     0.3,
		Mix: []forest.Share{
			{Tree: JacarandaKind, Weight: 3, From: overSea},
			{Tree: PlaneKind, Weight: 2, From: overSea},
			{Tree: PalmKind, Weight: 1, From: overSea},
		},
	})
	p.Stands().Define(StreetGreenRole, forest.Stand{
		Cells:      []string{VergeCell, SeparatorCell, IslandCell, IsletCell, GreenCell},
		Within:     []string{roads.Outline},
		PerHectare: streetPerHectare,
		Jitter:     0.35,
		Mix: []forest.Share{
			{Tree: JacarandaKind, Weight: 3, From: overSea},
			{Tree: PlaneKind, Weight: 2, From: overSea},
			{Tree: PalmKind, Weight: 2, From: overSea},
			{Tree: HydrangeaKind, Weight: 3, From: overSea},
			{Tree: StrelitziaKind, Weight: 2, From: overSea},
		},
	})
	p.Stands().Define(GardensRole, forest.Stand{
		Cells:      []string{EarthCell},
		PerHectare: gardenPerHectare,
		Jitter:     0.5,
		Mix: []forest.Share{
			{Tree: LaurelKind, Weight: 4, From: overSea},
			{Tree: BananaKind, Weight: 4, From: overSea},
			{Tree: PalmKind, Weight: 2, From: overSea},
			{Tree: JacarandaKind, Weight: 1, From: overSea},
			{Tree: DragonKind, Weight: 1, From: overSea},
			{Tree: AraucariaKind, Weight: 1, From: overSea},
			{Tree: BougainvilleaKind, Weight: 3, From: overSea},
			{Tree: HydrangeaKind, Weight: 2, From: overSea},
			{Tree: StrelitziaKind, Weight: 1, From: overSea},
		},
	})
}

func (g greenery) Define(p *forest.Plugin) {
	t := p.Types()
	for name, grown := range map[string]struct {
		spec forest.Spec
		// how high its crown is widest and where its underside is, metres over its foot
		girth, under float32
	}{
		JacarandaKind: {jacaranda(), 6.4, 3.2},
		PlaneKind:     {planeTree(), 10, 6.4},
		LaurelKind:    {laurel(), 5.3, 2.9},
		PalmKind:      {palm(), 6.9, 6.2},
		DragonKind:    {dragonTree(), 3.9, 3.2},
		AraucariaKind: {araucaria(), 3.4, 2.5},
		BananaKind:    {banana(), 2.4, 1.4},
	} {
		spec := grown.spec
		g.light.Shapes().Define(name, shade(spec.Height, spec.Crown, grown.girth, grown.under))
		spec.Shadow = light.Shadow{Cast: light.Baked, Shape: g.light.Shapes().Named(name)}
		t.Define(name, spec)
	}
	for name, spec := range map[string]forest.Spec{
		BougainvilleaKind: bougainvillea(),
		HydrangeaKind:     hydrangea(),
		StrelitziaKind:    strelitzia(),
	} {
		spec.Shadow = light.Shadow{Cast: light.NoShadow}
		t.Define(name, spec)
	}
	w := p.World()
	for _, f := range [][2]string{
		{AvenueKind, AvenueRole},
		{StreetGreenKind, StreetGreenRole},
		{GardensKind, GardensRole},
	} {
		kind.Define[fieldRow](w.Kinds(), f[0], w.Roster().Spec(world.EntityTemplate,
			comp.Load(func(r fieldRow) world.Position {
				corner := geom.NewVec((r.From.X+r.To.X-fieldSide)/2,
					(r.From.Y+r.To.Y-fieldSide)/2)
				return world.Position{AABB: plane.NewAABB(corner, fieldSide, fieldSide)}
			}),
			comp.Load(func(r fieldRow) world.Field { return world.Field{Size: r.To.Sub(r.From)} }),
			comp.Const(world.Aggregate{}),
			comp.Const(world.Fixed{}),
			ceremony.Plays(w.Roles().Named(f[1]))))
	}
}

// its trees near, nothing of its own far off: the forest draws them there
func (greenery) Look(a *world.Atlas, p *forest.Plugin) {
	for _, name := range []string{AvenueKind, StreetGreenKind, GardensKind} {
		a.Add(kind.Named[fieldRow](p.World().Kinds(), name), fieldSide, unseen).Nothing(lod.L4)
	}
}

// shade is what a tree so tall under a crown so wide casts its baked shadow by: its crown as
// two cones on the ring of its girth, down to its underside, on a trunk
func shade(height, crown, girth, under float32) []float32 {
	const sides = 8
	var corners []float32
	for k := range sides {
		ax, ay := round(k, sides, crown/2, 0)
		bx, by := round(k+1, sides, crown/2, 0)
		corners = append(corners,
			ax, ay, girth, bx, by, girth, 0, 0, height,
			ax, ay, girth, bx, by, girth, 0, 0, under)
	}
	trunk := 0.04 * crown
	return append(corners,
		-trunk, 0, 0, trunk, 0, 0, trunk, 0, under,
		-trunk, 0, 0, trunk, 0, under, -trunk, 0, under,
		0, -trunk, 0, 0, trunk, 0, 0, trunk, under,
		0, -trunk, 0, 0, trunk, under, 0, -trunk, under)
}

// plant is a tree's or a flower's body, metres off its foot: across, deep and up
type plant struct{ parts []model.Part }

// clump adds a clump of leaves wide across and tall round (x, y, z)
func (b *plant) clump(x, y, z, wide, tall float32) {
	b.parts = append(b.parts, model.Part{
		Shape: model.Spheroid,
		From:  [3]float32{x, y, z - tall/2},
		To:    [3]float32{x, y, z + tall/2},
		Wide:  wide,
		Paint: forest.Leaves,
	})
}

// leaf adds a long leaf or a frond from one place to another, wide across
func (b *plant) leaf(from, to [3]float32, wide float32) {
	b.parts = append(b.parts, model.Part{Shape: model.Spheroid, From: from, To: to, Wide: wide,
		Paint: forest.Leaves})
}

// limb adds a limb of wood from one place to another, wide at its foot and tip at its end
func (b *plant) limb(from, to [3]float32, wide, tip float32) {
	b.parts = append(b.parts, model.Part{Shape: model.Cone, From: from, To: to, Wide: wide,
		Tip: tip, Paint: forest.Wood})
}

// tier adds a whorl of boughs, a cone wide at base narrowing to its tip
func (b *plant) tier(base, tip, wide float32) {
	b.parts = append(b.parts, model.Part{
		Shape: model.Cone,
		From:  [3]float32{0, 0, base},
		To:    [3]float32{0, 0, tip},
		Wide:  wide,
		Paint: forest.Leaves,
	})
}

// round is where a part stands the k-th of n round the trunk, so far off it
func round(k, n int, off float32, turned float64) (float32, float32) {
	a := turned + 2*math.Pi*float64(k)/float64(n)
	return off * float32(math.Cos(a)), off * float32(math.Sin(a))
}

// broadleaf is a tree with a round crown in clumps over a trunk forking under it, so tall
// and its crown so wide
func broadleaf(height, crown float32) *plant {
	b := &plant{}
	fork := height - crown*0.95
	b.limb([3]float32{}, [3]float32{0, 0, height - 0.8*crown}, 0.07*crown, 0.045*crown)
	b.limb([3]float32{0, 0, fork}, [3]float32{-0.2 * crown, 0.08 * crown, height - 0.7*crown},
		0.045*crown, 0.03*crown)
	b.limb([3]float32{0, 0, fork}, [3]float32{0.2 * crown, -0.08 * crown, height - 0.7*crown},
		0.045*crown, 0.03*crown)
	for k := range 4 {
		x, y := round(k, 4, 0.26*crown, math.Pi/4)
		b.clump(x, y, height-0.64*crown, 0.46*crown, 0.42*crown)
	}
	for k := range 3 {
		x, y := round(k, 3, 0.2*crown, math.Pi/2)
		b.clump(x, y, height-0.4*crown, 0.5*crown, 0.46*crown)
	}
	b.clump(0, 0, height-0.26*crown, 0.52*crown, 0.5*crown)
	return b
}

// jacaranda is the town's street tree, 10 m under a spreading crown of 8, in violet blossom
func jacaranda() forest.Spec {
	return forest.Spec{
		Height: 10,
		Crown:  8,
		Sway:   0.35,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 58, G: 104, B: 62, A: 255},
			Leaves: color.RGBA{R: 108, G: 150, B: 92, A: 255},
			Trunk:  color.RGBA{R: 74, G: 60, B: 52, A: 255},
			Bears:  color.RGBA{R: 150, G: 118, B: 214, A: 255},
		},
		Parts: broadleaf(10, 8).parts,
	}
}

// planeTree is a street's plane, 14 m under a crown of 9
func planeTree() forest.Spec {
	return forest.Spec{
		Height: 14,
		Crown:  9,
		Sway:   0.3,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 52, G: 100, B: 46, A: 255},
			Leaves: color.RGBA{R: 112, G: 152, B: 64, A: 255},
			Trunk:  color.RGBA{R: 150, G: 142, B: 122, A: 255},
		},
		Parts: broadleaf(14, 9).parts,
	}
}

// laurel is a garden's tree of the island's laurel wood, 8 m under a dark crown of 6
func laurel() forest.Spec {
	return forest.Spec{
		Height: 8,
		Crown:  6,
		Sway:   0.3,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 30, G: 78, B: 44, A: 255},
			Leaves: color.RGBA{R: 64, G: 118, B: 60, A: 255},
			Trunk:  color.RGBA{R: 82, G: 62, B: 46, A: 255},
		},
		Parts: broadleaf(8, 6).parts,
	}
}

// palm is a Canary palm, 9 m: a stout trunk under a head of fronds 6 m across, six arching
// out and down and two standing
func palm() forest.Spec {
	b := &plant{}
	b.limb([3]float32{}, [3]float32{0, 0, 6.6}, 0.7, 0.55)
	b.limb([3]float32{0, 0, 6.2}, [3]float32{0, 0, 7.3}, 1.1, 0.7)
	for k := range 6 {
		x, y := round(k, 6, 2.5, 0.3)
		b.leaf([3]float32{x * 0.1, y * 0.1, 7.2}, [3]float32{x, y, 6.5}, 0.9)
	}
	for k := range 2 {
		x, y := round(k, 2, 1.1, 1.2)
		b.leaf([3]float32{0, 0, 7}, [3]float32{x, y, 8.7}, 0.8)
	}
	return forest.Spec{
		Height: 9,
		Crown:  6,
		Sway:   0.5,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 44, G: 92, B: 44, A: 255},
			Leaves: color.RGBA{R: 96, G: 140, B: 62, A: 255},
			Trunk:  color.RGBA{R: 112, G: 90, B: 66, A: 255},
		},
		Parts: b.parts,
	}
}

// dragonTree is the island's dragon tree, 5 m: a thick trunk forking into four limbs under an
// umbrella of 5
func dragonTree() forest.Spec {
	b := &plant{}
	b.limb([3]float32{}, [3]float32{0, 0, 2.1}, 0.75, 0.6)
	for k := range 4 {
		x, y := round(k, 4, 1.4, math.Pi/4)
		b.limb([3]float32{0, 0, 1.8}, [3]float32{x, y, 3.5}, 0.35, 0.25)
		b.clump(x, y, 3.9, 2.1, 1.3)
	}
	b.clump(0, 0, 4.2, 2.6, 1.5)
	return forest.Spec{
		Height: 5,
		Crown:  5,
		Sway:   0.1,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 52, G: 88, B: 66, A: 255},
			Leaves: color.RGBA{R: 104, G: 138, B: 104, A: 255},
			Trunk:  color.RGBA{R: 140, G: 128, B: 116, A: 255},
		},
		Parts: b.parts,
	}
}

// araucaria is a garden's Norfolk pine, 18 m: whorls of boughs 6 m wide at its foot, standing
// apart up its trunk
func araucaria() forest.Spec {
	const (
		height = 18
		whorls = 7
	)
	b := &plant{}
	b.limb([3]float32{}, [3]float32{0, 0, height - 0.3}, 0.5, 0.08)
	rise := float32(height-2.5) / whorls
	for i := range whorls {
		base := 2.5 + rise*float32(i)
		b.tier(base, base+rise*0.8, 6*(1-0.8*float32(i)/whorls))
	}
	return forest.Spec{
		Height: height,
		Crown:  6,
		Sway:   0.2,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 28, G: 72, B: 50, A: 255},
			Leaves: color.RGBA{R: 58, G: 108, B: 70, A: 255},
			Trunk:  color.RGBA{R: 92, G: 66, B: 48, A: 255},
		},
		Parts: b.parts,
	}
}

// banana is a banana plant, 3.5 m: a green stem and seven long leaves arching off it
func banana() forest.Spec {
	b := &plant{}
	b.limb([3]float32{}, [3]float32{0, 0, 2.1}, 0.36, 0.26)
	for k := range 7 {
		x, y := round(k, 7, 1.15, 0.2)
		b.leaf([3]float32{x * 0.15, y * 0.15, 1.9}, [3]float32{x, y, 2.5 + 0.12*float32(k)},
			0.6)
	}
	return forest.Spec{
		Height: 3.5,
		Crown:  3,
		Sway:   0.6,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 60, G: 116, B: 48, A: 255},
			Leaves: color.RGBA{R: 124, G: 170, B: 66, A: 255},
			Trunk:  color.RGBA{R: 118, G: 128, B: 70, A: 255},
		},
		Parts: b.parts,
	}
}

// bush is a flowering bush so tall and so wide, in clumps
func bush(height, wide float32) *plant {
	b := &plant{}
	b.limb([3]float32{}, [3]float32{0, 0, 0.5 * height}, 0.08*wide, 0.05*wide)
	for k := range 4 {
		x, y := round(k, 4, 0.24*wide, 0.5)
		b.clump(x, y, 0.45*height, 0.5*wide, 0.7*height)
	}
	b.clump(0, 0, 0.66*height, 0.56*wide, 0.66*height)
	return b
}

// bougainvillea is a garden's bush in magenta, 2.2 m
func bougainvillea() forest.Spec {
	return forest.Spec{
		Height: 2.2,
		Crown:  2.6,
		Sway:   0.4,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 126, G: 44, B: 92, A: 255},
			Leaves: color.RGBA{R: 196, G: 58, B: 128, A: 255},
			Trunk:  color.RGBA{R: 90, G: 70, B: 52, A: 255},
			Bears:  color.RGBA{R: 236, G: 110, B: 170, A: 255},
		},
		Parts: bush(2.2, 2.6).parts,
	}
}

// hydrangea is the island's roadside hydrangea, a metre high in blue heads
func hydrangea() forest.Spec {
	return forest.Spec{
		Height: 1.2,
		Crown:  1.6,
		Sway:   0.3,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 46, G: 92, B: 52, A: 255},
			Leaves: color.RGBA{R: 86, G: 136, B: 80, A: 255},
			Trunk:  color.RGBA{R: 84, G: 70, B: 50, A: 255},
			Bears:  color.RGBA{R: 122, G: 150, B: 228, A: 255},
		},
		Parts: bush(1.2, 1.6).parts,
	}
}

// strelitzia is the bird of paradise, the island's flower: a clump of upright leaves 1.3 m
// high, its flowers orange
func strelitzia() forest.Spec {
	b := &plant{}
	for k := range 6 {
		x, y := round(k, 6, 0.4, 0.4)
		b.leaf([3]float32{x * 0.2, y * 0.2, 0}, [3]float32{x, y, 1.1 + 0.03*float32(k)}, 0.28)
	}
	b.leaf([3]float32{}, [3]float32{0, 0, 1.28}, 0.3)
	return forest.Spec{
		Height: 1.3,
		Crown:  1.2,
		Sway:   0.4,
		Colours: forest.Colours{
			Crown:  color.RGBA{R: 44, G: 96, B: 60, A: 255},
			Leaves: color.RGBA{R: 82, G: 138, B: 86, A: 255},
			Trunk:  color.RGBA{R: 70, G: 96, B: 56, A: 255},
			Bears:  color.RGBA{R: 240, G: 150, B: 44, A: 255},
		},
		Parts: b.parts,
	}
}
