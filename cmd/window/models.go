package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"path/filepath"

	"github.com/kjkrol/gram/model"
)

// the models a house of the map stands as where one fits its rectangle: their files among the
// game's models (madeira/models) and the building tags the game's board lays them by
var modelled = []struct{ file, tag string }{
	{"casa-elementar", "elementar"},
	{"casa-pescador", "pescador"},
	{"casa-alpendre", "alpendre"},
	{"casa-sobrado", "sobrado"},
	{"venda", "venda"},
	{"quinta", "quinta"},
	{"moradia", "moradia"},
	{"predio", "predio"},
	{"casa-moderna", "moderna"},
	{"bloco", "bloco"},
}

// the map's buildings a model may stand as: homes, not a church, a shop or a garage
var homely = map[string]bool{
	"yes": true, "house": true, "residential": true, "detached": true, "apartments": true,
	"semidetached_house": true, "terrace": true, "bungalow": true, "farm": true, "villa": true,
}

// how far a model's length or width may lie off its rectangle's, a share of the rectangle's
const modelFit = 0.15

// houseModel is a model of a house as the window fits it, metres in its own frame off its
// middle: its walls' halves, its storeys, the middle of its door on the walls' outer face, the
// way out across that face and how wide the door is
type houseModel struct {
	tag     string
	half    pt
	storeys int
	door    pt
	out     pt
	wide    float64
}

// houseModels are the models of dir the window fits, each read from its file
func houseModels(dir string) ([]houseModel, error) {
	var out []houseModel
	for _, m := range modelled {
		data, err := os.ReadFile(filepath.Join(dir, m.file+".glb"))
		if err != nil {
			return nil, err
		}
		mesh, err := model.Read(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m.file, err)
		}
		plan := mesh.Plan()
		e := plan.Entrance()
		if e < 0 {
			return nil, fmt.Errorf("%s: no door", m.file)
		}
		var h pt
		// the walls, under the eaves' overhang
		for _, c := range mesh.FootprintUnder(1) {
			h = pt{max(h.x, math.Abs(float64(c[0]))), max(h.y, math.Abs(float64(c[1])))}
		}
		d := plan.Doors[e]
		at := pt{float64(d.Min[0]+d.Max[0]) / 2, float64(d.Min[1]+d.Max[1]) / 2}
		hm := houseModel{tag: m.tag, half: h,
			wide: float64(max(d.Max[0]-d.Min[0], d.Max[1]-d.Min[1]))}
		_, hm.storeys = plan.Storeys()
		if math.Abs(at.x)/h.x > math.Abs(at.y)/h.y {
			hm.out = pt{math.Copysign(1, at.x), 0}
			hm.door = pt{math.Copysign(h.x, at.x), at.y}
		} else {
			hm.out = pt{0, math.Copysign(1, at.y)}
			hm.door = pt{at.x, math.Copysign(h.y, at.y)}
		}
		out = append(out, hm)
	}
	return out, nil
}

// placedModel is a model standing in a building's rectangle: its outline corner after corner
// and its door with the way out
type placedModel struct {
	m       *houseModel
	corners [4]pt
	door    pt
}

// fittedModel is the model of models standing in r as its door at out says, its door that
// side, each of its length and width within modelFit of the rectangle's, its storeys the
// building's; its front on the rectangle's, across it in the middle. Of the models fitting
// alike, the building's id picks one; false where none fits.
func fittedModel(r rect, out pt, storeys int, id string, models []houseModel) (placedModel,
	bool) {
	depth, width := 2*r.hv, 2*r.hu
	if math.Abs(out.dot(r.u)) > 0.5 {
		depth, width = 2*r.hu, 2*r.hv
	}
	best, worst := []int(nil), modelFit
	for i, m := range models {
		if m.storeys != storeys {
			continue
		}
		across := pt{-m.out.y, m.out.x}
		md := 2 * math.Abs(m.half.dot(m.out))
		mw := 2 * math.Abs(m.half.dot(across))
		off := max(math.Abs(md-depth)/depth, math.Abs(mw-width)/width)
		switch {
		case off < worst-1e-9:
			best, worst = []int{i}, off
		case off <= worst+1e-9:
			best = append(best, i)
		}
	}
	if len(best) == 0 {
		return placedModel{}, false
	}
	h := fnv.New32a()
	h.Write([]byte(id))
	m := &models[best[int(h.Sum32())%len(best)]]
	across, side := pt{-m.out.y, m.out.x}, pt{-out.y, out.x}
	md := 2 * math.Abs(m.half.dot(m.out))
	mid := r.mid.add(out.mul(depth/2 - md/2))
	at := func(p pt) pt { return mid.add(out.mul(p.dot(m.out))).add(side.mul(p.dot(across))) }
	return placedModel{m: m, door: at(m.door), corners: [4]pt{
		at(pt{-m.half.x, -m.half.y}), at(pt{m.half.x, -m.half.y}),
		at(pt{m.half.x, m.half.y}), at(pt{-m.half.x, m.half.y}),
	}}, true
}
