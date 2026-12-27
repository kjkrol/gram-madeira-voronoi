package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/kjkrol/aabbworld/geom"
	"github.com/kjkrol/gram/plugins/board/mapfile"
)

// the building tags the game's board lays its kinds of building by (madeira/board.yaml)
const (
	hippedTag = "hipped"
	gabledTag = "gabled"
	flatTag   = "flat"
	shedTag   = "shed"
)

// A building's outline, metres: the least kept, and how much of it its rectangles may leave
// out or lay wrong, a share of its area, before its wings are tried, and how many times over
const (
	leastArea = 12
	// the narrowest a rectangle stands, and the narrowest one stands beside others of its
	// building or as a house: a narrower wing is none, a narrower building a shed
	leastWide  = 2.0
	houseWide  = 3.0
	misfit     = 0.1
	splitDepth = 2
	// how many places along each axis a shape is tried cut at
	cutsTried = 16
	// how near its outline an entrance of the map must lie to be the building's door, metres
	entranceOn = 3
	// the longest side a building is laid with, metres, a longer one laid as so many in a row:
	// the game's world holds no box larger
	longest = 60
)

// storeysBy is how many storeys a building the map tells none of stands, by the area of its
// outline: the median of those the map tells over this window (Funchal's centre), a hut 1
var storeysBy = []struct {
	under   float64
	storeys int
}{{30, 1}, {200, 2}, {400, 3}, {math.Inf(1), 4}}

// a storey of a building the map tells only the height of, metres
const storeyHigh = 3.2

type pt struct{ x, y float64 }

func (a pt) sub(b pt) pt          { return pt{a.x - b.x, a.y - b.y} }
func (a pt) add(b pt) pt          { return pt{a.x + b.x, a.y + b.y} }
func (a pt) mul(k float64) pt     { return pt{a.x * k, a.y * k} }
func (a pt) dot(b pt) float64     { return a.x*b.x + a.y*b.y }
func (a pt) dist(b pt) float64    { return math.Hypot(a.x-b.x, a.y-b.y) }
func (a pt) vec() geom.Vec        { return geom.NewVec(float32(a.x), float32(a.y)) }
func ptOf(v geom.Vec) pt          { return pt{float64(v.X), float64(v.Y)} }
func lerp(a, b pt, t float64) pt  { return a.add(b.sub(a).mul(t)) }
func cross(a, b pt) float64       { return a.x*b.y - a.y*b.x }
func half(n pt, c float64) plane2 { return plane2{n, c} }

// plane2 is the half-plane n·p <= c
type plane2 struct {
	n pt
	c float64
}

// shape is an outline with its holes, the world's metres
type shape struct {
	outer []pt
	holes [][]pt
	// the way its rectangles lie where its row tells it, radians
	axis  float64
	rowed bool
}

// moments are a shape's area, its centre and its second moments about the centre
type moments struct {
	a, cx, cy, sxx, syy, sxy float64
}

func ringMoments(r []pt) (a, mx, my, ixx, iyy, ixy float64) {
	for i := range r {
		p, q := r[i], r[(i+1)%len(r)]
		c := cross(p, q)
		a += c / 2
		mx += (p.x + q.x) * c / 6
		my += (p.y + q.y) * c / 6
		ixx += (p.x*p.x + p.x*q.x + q.x*q.x) * c / 12
		iyy += (p.y*p.y + p.y*q.y + q.y*q.y) * c / 12
		ixy += (p.x*q.y + 2*p.x*p.y + 2*q.x*q.y + q.x*p.y) * c / 24
	}
	return
}

func (s shape) moments() moments {
	var a, mx, my, ixx, iyy, ixy float64
	add := func(r []pt, sign float64) {
		ra, rmx, rmy, rixx, riyy, rixy := ringMoments(r)
		if ra < 0 {
			ra, rmx, rmy, rixx, riyy, rixy = -ra, -rmx, -rmy, -rixx, -riyy, -rixy
		}
		a += sign * ra
		mx += sign * rmx
		my += sign * rmy
		ixx += sign * rixx
		iyy += sign * riyy
		ixy += sign * rixy
	}
	add(s.outer, 1)
	for _, h := range s.holes {
		add(h, -1)
	}
	if a <= 0 {
		return moments{}
	}
	cx, cy := mx/a, my/a
	return moments{a: a, cx: cx, cy: cy, sxx: ixx - a*cx*cx, syy: iyy - a*cy*cy,
		sxy: ixy - a*cx*cy}
}

// rect is a rectangle: its middle, its axes and its half sides along them
type rect struct {
	mid    pt
	u, v   pt
	hu, hv float64
}

func (r rect) area() float64 { return 4 * r.hu * r.hv }
func (r rect) wide() float64 { return 2 * min(r.hu, r.hv) }

func (r rect) corners() [4]pt {
	a, b := r.u.mul(r.hu), r.v.mul(r.hv)
	return [4]pt{r.mid.sub(a).sub(b), r.mid.add(a).sub(b), r.mid.add(a).add(b),
		r.mid.sub(a).add(b)}
}

func (r rect) planes() [4]plane2 {
	return [4]plane2{
		half(r.u, r.u.dot(r.mid)+r.hu), half(r.u.mul(-1), -r.u.dot(r.mid)+r.hu),
		half(r.v, r.v.dot(r.mid)+r.hv), half(r.v.mul(-1), -r.v.dot(r.mid)+r.hv),
	}
}

// fitted is the rectangle of a shape's own area on the axes of its walls, as long and as wide
// as its spread along each, its middle the shape's
func fitted(s shape, m moments) rect {
	phi := wallsOf(s.outer)
	if s.rowed {
		phi = s.axis
	}
	u := pt{math.Cos(phi), math.Sin(phi)}
	v := pt{-u.y, u.x}
	su := m.sxx*u.x*u.x + 2*m.sxy*u.x*u.y + m.syy*u.y*u.y
	sv := m.sxx*v.x*v.x + 2*m.sxy*v.x*v.y + m.syy*v.y*v.y
	l, w := math.Sqrt(12*max(su, 0)/m.a), math.Sqrt(12*max(sv, 0)/m.a)
	if l <= 0 || w <= 0 {
		return rect{}
	}
	k := math.Sqrt(m.a / (l * w))
	return rect{mid: pt{m.cx, m.cy}, u: u, v: v, hu: l * k / 2, hv: w * k / 2}
}

// wallsOf is the way a ring's walls mostly run, radians, its edges weighed by their lengths and
// their angles taken modulo a right one
func wallsOf(ring []pt) float64 {
	var sin, cos float64
	for i := range ring {
		d := ring[(i+1)%len(ring)].sub(ring[i])
		l := math.Hypot(d.x, d.y)
		a := 4 * math.Atan2(d.y, d.x)
		sin, cos = sin+l*math.Sin(a), cos+l*math.Cos(a)
	}
	return math.Atan2(sin, cos) / 4
}

// clipRing is ring cut to a half-plane (Sutherland-Hodgman): a ring of the same area there
func clipRing(ring []pt, h plane2) []pt {
	var out []pt
	for i := range ring {
		p, q := ring[i], ring[(i+1)%len(ring)]
		dp, dq := h.n.dot(p)-h.c, h.n.dot(q)-h.c
		if dp <= 0 {
			out = append(out, p)
		}
		if (dp < 0 && dq > 0) || (dp > 0 && dq < 0) {
			out = append(out, lerp(p, q, dp/(dp-dq)))
		}
	}
	return out
}

func (s shape) clipped(h plane2) shape {
	out := shape{outer: clipRing(s.outer, h), axis: s.axis, rowed: s.rowed}
	for _, r := range s.holes {
		if c := clipRing(r, h); len(c) >= 3 {
			out.holes = append(out.holes, c)
		}
	}
	return out
}

func ringArea(r []pt) float64 {
	a, _, _, _, _, _ := ringMoments(r)
	return math.Abs(a)
}

// within is how much of the shape the rectangle covers, square metres
func (s shape) within(r rect) float64 {
	in := s
	for _, h := range r.planes() {
		in = in.clipped(h)
		if len(in.outer) < 3 {
			return 0
		}
	}
	a := ringArea(in.outer)
	for _, h := range in.holes {
		a -= ringArea(h)
	}
	return max(a, 0)
}

// wings are the rectangles a shape is laid as and how much of it they lay wrong, square metres:
// its own rectangle where that misses little, else its two halves' at the cut that misses
// least, each laid so in turn
func (s shape) wings(depth int) ([]rect, float64) {
	m := s.moments()
	r := fitted(s, m)
	if r.area() == 0 {
		return nil, m.a
	}
	in := s.within(r)
	miss := (m.a - in) + (r.area() - in)
	if miss <= misfit*m.a || depth == 0 {
		return []rect{r}, miss
	}
	var cuts []plane2
	for _, axis := range []pt{r.u, r.v} {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range s.outer {
			lo, hi = min(lo, axis.dot(p)), max(hi, axis.dot(p))
		}
		var at []float64
		for _, ring := range append([][]pt{s.outer}, s.holes...) {
			for _, p := range ring {
				if c := axis.dot(p); c > lo+1.5 && c < hi-1.5 {
					at = append(at, math.Round(c*2)/2)
				}
			}
		}
		slices.Sort(at)
		at = slices.Compact(at)
		for k := range min(len(at), cutsTried) {
			cuts = append(cuts, half(axis, at[k*len(at)/min(len(at), cutsTried)]))
		}
	}
	best, bestMiss := []rect{r}, miss
	for _, h := range cuts {
		a := s.clipped(h)
		b := s.clipped(half(h.n.mul(-1), -h.c))
		if len(a.outer) < 3 || len(b.outer) < 3 {
			continue
		}
		ra, ma := a.wings(depth - 1)
		rb, mb := b.wings(depth - 1)
		if len(ra) == 0 || len(rb) == 0 {
			continue
		}
		if ma+mb < bestMiss {
			best, bestMiss = append(slices.Clone(ra), rb...), ma+mb
		}
	}
	return best, bestMiss
}

// osmAnswer is an Overpass answer of ways and relations with their geometries and of nodes
type osmAnswer struct {
	Elements []struct {
		Type     string            `json:"type"`
		ID       int64             `json:"id"`
		Lat      float64           `json:"lat"`
		Lon      float64           `json:"lon"`
		Tags     map[string]string `json:"tags"`
		Geometry []struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"geometry"`
		Members []struct {
			Role     string `json:"role"`
			Geometry []struct {
				Lat float64 `json:"lat"`
				Lon float64 `json:"lon"`
			} `json:"geometry"`
		} `json:"members"`
	} `json:"elements"`
}

// frame turns a longitude and latitude into the island's world: metres east of its west edge and
// south of its north edge, as gramap projects it round the island's middle
type frame struct {
	lon, lat float64
	w, h     float64
}

func (f frame) at(lon, lat float64) pt {
	const earth = 6371000.0
	lat0 := f.lat * math.Pi / 180
	x := (lon - f.lon) * math.Pi / 180 * earth * math.Cos(lat0)
	y := (f.lat - lat) * math.Pi / 180 * earth
	return pt{x + f.w/2, y + f.h/2}
}

// building is one of the map's: its outline, its tags and its rectangles
type building struct {
	id    string
	tags  map[string]string
	shape shape
	area  float64
	wings []rect
	miss  float64
	// addresses are those the map tells within its outline or by it
	addresses []address
}

// tally is what became of the map's buildings
type tally struct {
	read, outside, tiny, wingsDropped, split, wings          int
	slender, sheds                                           int
	rows, rowed, apart, joined, left, walls, askew           int
	landmarks, landmarksWhole, onLandmark                    int
	outlined, outlinedDoors                                  int
	outlinedArea                                             float64
	unoutlined                                               [unoutlinedWhys]int
	widest, leftWidest                                       float64
	kept                                                     int
	area, laid                                               float64
	overlapNeighbour, overlapPavement, doorsOfMap, doorsLaid int
	nested, doorsBarred, numbered                            int
	byTag, models                                            map[string]int
	storeys                                                  map[int]int
	defaulted                                                int
	passages, cutBack, cutApart, offWay, gone                int
	doorsOnto, doorsByPath, doorsNoWalk, doorsWalled         int
	doorsWing                                                int
	paths                                                    float64
}

// houses are the window's buildings of the map read, their outlines and their rectangles,
// before they are laid off the ways
type houses struct {
	bs        []building
	entrances []pt
	ways      *band
	models    []houseModel
	place     func(geom.Vec) [2]float64
	t         tally
}

// buildingsOf are the window's buildings of the map in file, read and each fitted with its
// rectangles
func buildingsOf(file string, fr frame, all []mapfile.Feature, sections map[string]mapfile.Section,
	models []houseModel, win window, place func(geom.Vec) [2]float64) (*houses, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var ans osmAnswer
	if err := json.Unmarshal(data, &ans); err != nil {
		return nil, err
	}
	told, err := addressesOf(addressesFile, fr)
	if err != nil {
		return nil, err
	}
	t := tally{byTag: map[string]int{}, models: map[string]int{}, storeys: map[int]int{}}
	in := func(p pt) bool {
		return p.x >= float64(win.x0) && p.x <= float64(win.x0+win.w) &&
			p.y >= float64(win.y0) && p.y <= float64(win.y0+win.h)
	}
	var bs []building
	var entrances []pt
	for _, e := range ans.Elements {
		switch {
		case e.Type == "node" && e.Tags["entrance"] != "":
			if p := fr.at(e.Lon, e.Lat); in(p) {
				entrances = append(entrances, p)
			}
			continue
		case e.Tags["building"] == "":
			continue
		}
		var s shape
		switch e.Type {
		case "way":
			for _, g := range e.Geometry {
				s.outer = append(s.outer, fr.at(g.Lon, g.Lat))
			}
		case "relation":
			var outers, inners [][]pt
			for _, m := range e.Members {
				var ring []pt
				for _, g := range m.Geometry {
					ring = append(ring, fr.at(g.Lon, g.Lat))
				}
				if m.Role == "inner" {
					inners = append(inners, ring)
				} else {
					outers = append(outers, ring)
				}
			}
			outers, inners = chained(outers), chained(inners)
			if len(outers) == 0 {
				continue
			}
			slices.SortFunc(outers, func(a, b []pt) int {
				return -cmpFloat(ringArea(a), ringArea(b))
			})
			s = shape{outer: outers[0], holes: inners}
		}
		if n := len(s.outer); n > 1 && s.outer[0] == s.outer[n-1] {
			s.outer = s.outer[:n-1]
		}
		if len(s.outer) < 3 {
			continue
		}
		t.read++
		if slices.ContainsFunc(s.outer, func(p pt) bool { return !in(p) }) {
			t.outside++
			continue
		}
		m := s.moments()
		if m.a < leastArea {
			t.tiny++
			continue
		}
		wings, miss := s.laid(m)
		bs = append(bs, building{id: fmt.Sprintf("building/%s/%d", e.Type, e.ID), tags: e.Tags,
			shape: s, area: m.a, wings: wings, miss: miss, addresses: told.of(s)})
	}
	if bs, err = withLandmarks(bs, landmarksFile, fr, in); err != nil {
		return nil, err
	}
	t.rows, t.rowed = inRows(bs, adjoining(bs))
	return &houses{bs: bs, entrances: entrances, ways: wayBand(all, sections), models: models,
		place: place, t: t}, nil
}

// how long a way's centre line runs within a building's outline for the map to lay the
// building over the way, metres: a passage under it, a roof over a street
const passageThrough = 1.0

// outlines are the buildings' outlines as the features have them, with their kinds
func (h *houses) outlines() map[string]outline {
	out := map[string]outline{}
	for _, b := range h.bs {
		out[b.id] = outline{shape: h.placed(b.shape), tags: fmt.Sprintf(" [building=%s]",
			b.tags["building"])}
	}
	return out
}

func (h *houses) placed(s shape) shape {
	ring := func(r []pt) []pt {
		out := make([]pt, len(r))
		for i, p := range r {
			c := h.place(p.vec())
			out[i] = pt{c[0], c[1]}
		}
		return out
	}
	out := shape{outer: ring(s.outer)}
	for _, r := range s.holes {
		out.holes = append(out.holes, ring(r))
	}
	return out
}

// walls are the buildings' outlines a street is fitted to, as features: all but those the map
// lays over a carriageway or a pedestrian street, whose walls do not front it
func (h *houses) walls(ways *wayIndex) []feature {
	var out []feature
	for _, b := range h.bs {
		s := h.placed(b.shape)
		if ways.through(s, carriageway, pedestrianWay) >= passageThrough {
			h.t.passages++
			continue
		}
		var coords [][][2]float64
		for _, r := range append([][]pt{s.outer}, s.holes...) {
			ring := make([][2]float64, 0, len(r)+1)
			for _, p := range append(r, r[0]) {
				ring = append(ring, [2]float64{p.x, p.y})
			}
			coords = append(coords, ring)
		}
		out = append(out, feature{"Feature", b.id, map[string]string{"building": "yes"},
			geometry{"Polygon", coords}})
	}
	return out
}

// lay is the buildings as features, each its rectangles off the ways' strips and tagged as the
// game lays them with their storeys, and a door on each where the map tells an entrance on its
// outline, else on its side facing the nearest way; a home's rectangle stands as one of models
// where one fits it, its door that side. A building of which less than leastArea is left off
// the ways stands not at all.
func (h *houses) lay(ways *wayIndex) []feature {
	bs, pavement, models, place := h.bs, h.ways, h.models, h.place
	t := &h.t
	var ls []laidRect
	var stand [][]pt
	// whether the ground under each landmark's model is laid whole, on its outline
	var whole []bool
	outlines := map[int]outlineLaid{}
	for bi, b := range bs {
		if l := landmarkOf(b.id); l != nil {
			stand = append(stand, b.shape.outer)
			ring, ok := landmarkGround(b, ways)
			if whole = append(whole, ok); ok {
				outlines[bi] = outlineLaid{ring: ring, tag: landmarkTag, storeys: 1}
				t.landmarksWhole++
			}
			r := l.box(b.shape)
			at := place(r.mid.vec())
			log.Printf("landmark %s (%s): its model's middle %.2f, %.2f east and north in the "+
				"level's file, turned %.2f°, its box %.1f by %.1f m", l.tag, l.element,
				at[0], at[1], math.Atan2(r.u.y, r.u.x)*180/math.Pi, 2*r.hu, 2*r.hv)
			t.landmarks++
		}
	}
	for bi, b := range bs {
		var kept []rect
		var left float64
		stood := false
		for _, r := range b.wings {
			if r.area() < leastArea {
				t.wingsDropped++
				continue
			}
			stood = true
			pieces, cuts := offWays(r, b.shape, ways)
			switch {
			case len(pieces) == 0:
				t.offWay++
			case cuts > 0 && len(pieces) > 1:
				t.cutApart++
			case cuts > 0:
				t.cutBack++
			}
			for _, p := range pieces {
				if p.area() < leastArea {
					t.wingsDropped++
					continue
				}
				kept = append(kept, p)
				left += p.area()
			}
		}
		if len(kept) == 0 || left < leastArea {
			if stood {
				t.gone++
			}
			continue
		}
		slender := len(kept)
		kept = slices.DeleteFunc(kept, func(r rect) bool { return r.wide() < leastWide })
		if stout := slices.ContainsFunc(kept, func(r rect) bool {
			return r.wide() >= houseWide
		}); stout {
			kept = slices.DeleteFunc(kept, func(r rect) bool { return r.wide() < houseWide })
		}
		if t.slender += slender - len(kept); len(kept) == 0 {
			t.gone++
			continue
		}
		kept = rowed(kept)
		t.area += b.area
		t.kept++
		if len(kept) > 1 {
			t.split++
		}
		tag, storeys, told := kindOf(b.tags, b.area)
		if !slices.ContainsFunc(kept, func(r rect) bool { return r.wide() >= houseWide }) &&
			tag != shedTag {
			tag, storeys, told = shedTag, 1, false
			t.sheds++
		}
		at := addressed(kept, b.addresses)
		var ring []pt
		if tag != shedTag && landmarkOf(b.id) == nil && !slices.ContainsFunc(stand,
			func(l []pt) bool { return holds(l, kept[0].mid) }) {
			r, why, ok := h.outlined(b, ways)
			switch {
			case ok:
				ring = r
				kind := tenementTag
				if tag == flatTag {
					kind = slabTag
				}
				numbered := slices.IndexFunc(at, func(a address) bool { return a.number != "" })
				outlines[bi] = outlineLaid{ring: r, tag: kind, storeys: storeys,
					at: at[max(numbered, 0)]}
				t.outlined++
				t.outlinedArea += ringArea(r)
				t.byTag[kind]++
				if !told {
					t.defaulted++
				}
			case why < unoutlinedWhys:
				t.unoutlined[why]++
			}
		}
		for k, r := range kept {
			id := b.id
			if k > 0 {
				id = fmt.Sprintf("%s/%d", b.id, k+1)
			}
			lr := laidRect{r: r, owner: bi, id: id, tag: tag, storeys: storeys, told: told,
				address: at[k], outlined: ring != nil}
			// under a landmark's model the ground is laid as under any building, and nothing
			// else stands: on its outline whole, its rectangles then standing for it among the
			// others' alone, else in them
			li := slices.IndexFunc(stand, func(l []pt) bool { return holds(l, r.mid) })
			if li >= 0 {
				lr.tag, lr.storeys, lr.told, lr.landmark = landmarkTag, 1, true, true
				if lr.outlined = whole[li]; !lr.outlined {
					t.onLandmark++
				}
			}
			ls = append(ls, lr)
		}
	}
	ls = unnested(ls, t)
	walls := adjoining(bs)
	t.walls = len(walls)
	for pair := range walls {
		if a, b := bs[pair[0]].wings, bs[pair[1]].wings; len(a) > 0 && len(b) > 0 {
			if _, _, _, _, one := facing(a[0], b[0]); !one &&
				quarter(math.Atan2(a[0].u.y, a[0].u.x), math.Atan2(b[0].u.y, b[0].u.x)) > 1e-3 {
				t.askew++
			}
		}
	}
	t.apart, t.widest = unjoined(ls, walls)
	t.joined = joined(ls, walls, func(r rect) bool {
		cs := r.corners()
		_, on := ways.onto(cs[:])
		return !on
	})
	t.left, t.leftWidest = unjoined(ls, walls)
	idx := indexed(ls)
	doors, stands := h.doorways(ls, idx, ways)
	var out []feature
	for i, l := range ls {
		r := l.r
		if l.outlined {
			// its rectangles stand for it among the others', its doors laid on its outline
			if d := doors[i]; !l.landmark && !d.barred && stands[i] {
				o := outlines[l.owner]
				o.doors = append(o.doors, d.at)
				outlines[l.owner] = o
				t.outlinedDoors++
			}
			continue
		}
		t.wings++
		if !l.told {
			t.defaulted++
		}
		t.laid += r.area()
		t.byTag[l.tag]++
		t.storeys[l.storeys]++
		if pavement.touches(r) {
			t.overlapPavement++
		}
		corners, tag := r.corners(), l.tag
		var door, out2 pt
		barred := true
		if l.tag != shedTag && !l.landmark {
			// a door before another building, or of one whose middle lies in another's, the
			// board would find on the other's cell
			d := doors[i]
			door, out2, barred = d.at, d.out, d.barred
			switch {
			case barred:
				t.doorsBarred++
			case !stands[i]:
				barred = true
				t.doorsWing++
			case d.ofMap:
				t.doorsOfMap++
			default:
				t.doorsLaid++
			}
		}
		entrance := map[string]string{"entrance": "yes"}
		if !barred && !l.landmark && homely[bs[l.owner].tags["building"]] {
			pm, ok := fittedModel(r, out2, l.storeys, l.id, models)
			if _, on := ways.onto(pm.corners[:]); ok && !on &&
				!idx.hit(pm.door.add(out2.mul(doorClear)), i, ls) {
				corners, door, tag = pm.corners, pm.door, pm.m.tag
				entrance["width"] = strconv.FormatFloat(pm.m.wide, 'f', 2, 64)
				t.models[tag]++
			}
		}
		ring := make([][2]float64, 0, 5)
		for _, c := range append(corners[:], corners[0]) {
			ring = append(ring, place(c.vec()))
		}
		tags := map[string]string{
			"building":        tag,
			"building:levels": strconv.Itoa(l.storeys),
		}
		if l.address.number != "" {
			tags["addr:housenumber"] = l.address.number
			t.numbered++
		}
		if l.address.street != "" {
			tags["addr:street"] = l.address.street
		}
		out = append(out, feature{"Feature", l.id, tags,
			geometry{"Polygon", [][][2]float64{ring}}})
		if !barred {
			out = append(out, feature{"Feature", "entrance/" + strings.TrimPrefix(l.id,
				"building/"), entrance, geometry{"Point", place(door.vec())}})
			path, long, reached := pathOf(door, out2, ways, idx, ls)
			switch {
			case ways.opensOnto(door, out2):
				t.doorsOnto++
			case reached:
				t.doorsByPath++
				t.paths += long
				out = append(out, pathFeature(l.id, path,
					func(p pt) [2]float64 { return place(p.vec()) }))
			default:
				t.doorsNoWalk++
				if len(ways.walksNear(door.add(out2.mul(doorClear)), pathMost)) > 0 {
					t.doorsWalled++
				}
			}
		}
	}
	for bi, b := range bs {
		if o, ok := outlines[bi]; ok {
			out = append(out, h.ringFeatures(b.id, o.tag, o.storeys, o.at, o.ring, o.doors)...)
			t.storeys[o.storeys]++
			if o.at.number != "" {
				t.numbered++
			}
		}
	}
	rs := make([]rect, len(ls))
	owners := make([]int, len(ls))
	for i, l := range ls {
		rs[i], owners[i] = l.r, l.owner
	}
	t.overlapNeighbour = overlapping(rs, owners)
	t.report()
	return out
}

// how many times a rectangle is cut off the ways before what is left of it is given up, and
// the narrowest a piece of it is kept, metres
const (
	cutsMost       = 64
	pieceNarrowest = 1.5
	// how much of a rectangle on a way's strip is no matter, square metres
	offTolerance = 0.01
)

// offWays are the pieces of a rectangle off the ways' strips, each a rectangle: its side
// reaching onto a strip shortened, or the rectangle cut across the strip and the piece on it
// dropped, whichever keeps the more of the outline s; with how many cuts it took
func offWays(r rect, s shape, ways *wayIndex) ([]rect, int) {
	todo, cuts := []rect{r}, 0
	var out []rect
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		cs := c.corners()
		q, ok := ways.onto(cs[:])
		if !ok {
			out = append(out, c)
			continue
		}
		if cuts++; cuts > cutsMost {
			continue
		}
		todo = append(todo, apart(c, q, s)...)
	}
	return out, cuts
}

// onto is the strip a convex outline lies on most, but a square's
func (w *wayIndex) onto(cs []pt) ([]pt, bool) {
	lo, hi := boxOf(cs)
	var best []pt
	most := offTolerance
	for _, i := range w.near(lo, hi) {
		st := w.strips[i]
		if st.class == squareWay {
			continue
		}
		if a := inConvex(shape{outer: st.quad}, cs); a > most {
			best, most = st.quad, a
		}
	}
	return best, best != nil
}

// apart are the pieces of a rectangle either side of a strip lying on it, along the axis
// whose pieces keep the more of the outline s; a piece narrower than pieceNarrowest, or with
// less than half of it on the outline, is dropped
func apart(r rect, quad []pt, s shape) []rect {
	on := shape{outer: quad}
	for _, h := range r.planes() {
		on = on.clipped(h)
		if len(on.outer) < 3 {
			return []rect{r}
		}
	}
	var best []rect
	bestKept, bestArea := -1.0, -1.0
	for k, axis := range []pt{r.u, r.v} {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range on.outer {
			lo, hi = min(lo, axis.dot(p)), max(hi, axis.dot(p))
		}
		m, hw := axis.dot(r.mid), r.hu
		if k == 1 {
			hw = r.hv
		}
		var pieces []rect
		var kept, area float64
		for _, span := range [2][2]float64{{m - hw, lo}, {hi, m + hw}} {
			if span[1]-span[0] < pieceNarrowest {
				continue
			}
			p := r
			p.mid = r.mid.add(axis.mul((span[0]+span[1])/2 - m))
			if k == 0 {
				p.hu = (span[1] - span[0]) / 2
			} else {
				p.hv = (span[1] - span[0]) / 2
			}
			in := s.within(p)
			if in < nestedIn*p.area() {
				continue
			}
			pieces = append(pieces, p)
			kept, area = kept+in, area+p.area()
		}
		if kept > bestKept || kept == bestKept && area > bestArea {
			best, bestKept, bestArea = pieces, kept, area
		}
	}
	return best
}

// laidRect is a rectangle a building is laid as, with what it is laid of
type laidRect struct {
	r       rect
	owner   int
	id, tag string
	storeys int
	told    bool
	address address
	// landmark: the ground under a landmark's model, which stands by the board's own line
	landmark bool
	// outlined: its building stands on its outline, this rectangle only keeping its place
	// among the others'
	outlined bool
}

// outlineLaid is a building standing on its outline: the outline, its kind, its storeys, its
// address and its doors
type outlineLaid struct {
	ring    []pt
	tag     string
	storeys int
	at      address
	doors   []pt
}

// how far before a door the way out must be clear of other buildings, metres, and how much of a
// rectangle lying within another building's makes it a part of that one, left out
const (
	doorClear = 0.8
	nestedIn  = 0.5
)

// rectIndex finds the rectangles over a place, by square of 32 m
type rectIndex map[[2]int][]int

func indexed(ls []laidRect) rectIndex {
	idx := rectIndex{}
	for i, l := range ls {
		cs := l.r.corners()
		lo, hi := cs[0], cs[0]
		for _, c := range cs[1:] {
			lo, hi = pt{min(lo.x, c.x), min(lo.y, c.y)}, pt{max(hi.x, c.x), max(hi.y, c.y)}
		}
		x0, x1 := int(math.Floor(lo.x/bandSquare)), int(math.Floor(hi.x/bandSquare))
		y0, y1 := int(math.Floor(lo.y/bandSquare)), int(math.Floor(hi.y/bandSquare))
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				idx[[2]int{x, y}] = append(idx[[2]int{x, y}], i)
			}
		}
	}
	return idx
}

// hit is whether p lies in a rectangle but self's
func (idx rectIndex) hit(p pt, self int, ls []laidRect) bool {
	for _, j := range idx[[2]int{int(math.Floor(p.x / bandSquare)),
		int(math.Floor(p.y / bandSquare))}] {
		if j == self {
			continue
		}
		r := ls[j].r
		d := p.sub(r.mid)
		if math.Abs(d.dot(r.u)) <= r.hu && math.Abs(d.dot(r.v)) <= r.hv {
			return true
		}
	}
	return false
}

// unnested are the rectangles but those lying half or more within a larger one of another
// building: a building's part the map draws inside a block drawn whole
func unnested(ls []laidRect, t *tally) []laidRect {
	idx := indexed(ls)
	gone := map[int]bool{}
	seen := map[[2]int]bool{}
	for _, ids := range idx {
		for a := range ids {
			for b := range ids {
				i, j := ids[a], ids[b]
				if i == j || ls[i].owner == ls[j].owner || seen[[2]int{i, j}] {
					continue
				}
				seen[[2]int{i, j}] = true
				ri, rj := ls[i].r, ls[j].r
				if ri.area() > rj.area() {
					continue
				}
				corners := ri.corners()
				if (shape{outer: corners[:]}).within(rj) >= nestedIn*ri.area() {
					gone[i] = true
				}
			}
		}
	}
	t.nested = len(gone)
	var out []laidRect
	for i, l := range ls {
		if !gone[i] {
			out = append(out, l)
		}
	}
	return out
}

// rowed are rectangles with none longer than longest, a longer one cut across into equal pieces
func rowed(rs []rect) []rect {
	var out []rect
	for _, r := range rs {
		nu, nv := int(math.Ceil(2*r.hu/longest)), int(math.Ceil(2*r.hv/longest))
		for i := range nu {
			for j := range nv {
				mid := r.mid.add(r.u.mul(r.hu * (2*(float64(i)+0.5)/float64(nu) - 1))).
					add(r.v.mul(r.hv * (2*(float64(j)+0.5)/float64(nv) - 1)))
				out = append(out, rect{mid: mid, u: r.u, v: r.v, hu: r.hu / float64(nu),
					hv: r.hv / float64(nv)})
			}
		}
	}
	return out
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// chained are the rings the lines make joined end to end
func chained(lines [][]pt) [][]pt {
	var rings [][]pt
	left := slices.Clone(lines)
	for len(left) > 0 {
		ring := left[0]
		left = left[1:]
		for ring[0] != ring[len(ring)-1] {
			joined := false
			for i, l := range left {
				switch {
				case l[0] == ring[len(ring)-1]:
					ring = append(ring, l[1:]...)
				case l[len(l)-1] == ring[len(ring)-1]:
					r := slices.Clone(l)
					slices.Reverse(r)
					ring = append(ring, r[1:]...)
				default:
					continue
				}
				left = append(left[:i], left[i+1:]...)
				joined = true
				break
			}
			if !joined {
				break
			}
		}
		if len(ring) >= 4 && ring[0] == ring[len(ring)-1] {
			rings = append(rings, ring[:len(ring)-1])
		}
	}
	return rings
}

// kindOf is the kind of building the game lays a building of the map's tags and area as, its
// storeys, and whether the map told them
func kindOf(tags map[string]string, area float64) (string, int, bool) {
	storeys, told := 0, false
	if v, err := strconv.ParseFloat(tags["building:levels"], 64); err == nil && v >= 1 {
		storeys, told = int(math.Round(v)), true
	} else if h, ok := heightOf(tags); ok {
		storeys, told = max(1, int(math.Round(h/storeyHigh))), true
	}
	small := false
	switch tags["building"] {
	case "shed", "garage", "garages", "kiosk", "hut", "roof", "carport", "toilets":
		small = true
	}
	if !told {
		for _, s := range storeysBy {
			if area < s.under {
				storeys = s.storeys
				break
			}
		}
		switch tags["building"] {
		case "apartments", "hotel", "office":
			storeys = max(storeys, 4)
		case "church", "cathedral", "chapel":
			storeys = 3
		}
		if small {
			storeys = 1
		}
	}
	storeys = min(storeys, 20)
	switch {
	case small && storeys == 1:
		return shedTag, storeys, told
	case tags["roof:shape"] == "flat":
		return flatTag, storeys, told
	case tags["roof:shape"] == "gabled":
		return gabledTag, storeys, told
	case tags["roof:shape"] != "":
		return hippedTag, storeys, told
	case storeys >= 5 || area >= 600:
		return flatTag, storeys, told
	}
	return hippedTag, storeys, told
}

// heightOf is how high the map tells a building stands, metres
func heightOf(tags map[string]string) (float64, bool) {
	h, err := strconv.ParseFloat(strings.TrimSuffix(tags["height"], " m"), 64)
	return h, err == nil && h > 0
}

// band is the roads' carriageways or their pavements: segments with how far either side they
// reach, by square of 32 m
type band struct {
	segs map[[2]int][]bandSeg
}

type bandSeg struct {
	a, b  pt
	reach float64
}

const bandSquare = 32

func (b *band) add(s bandSeg) {
	lo := pt{min(s.a.x, s.b.x) - s.reach, min(s.a.y, s.b.y) - s.reach}
	hi := pt{max(s.a.x, s.b.x) + s.reach, max(s.a.y, s.b.y) + s.reach}
	for x := int(math.Floor(lo.x / bandSquare)); x <= int(math.Floor(hi.x/bandSquare)); x++ {
		for y := int(math.Floor(lo.y / bandSquare)); y <= int(math.Floor(hi.y/bandSquare)); y++ {
			b.segs[[2]int{x, y}] = append(b.segs[[2]int{x, y}], s)
		}
	}
}

// within is whether p lies within a segment's reach of its line
func (b *band) within(p pt) bool {
	for _, s := range b.segs[[2]int{int(math.Floor(p.x / bandSquare)),
		int(math.Floor(p.y / bandSquare))}] {
		if segDist(p, s.a, s.b) < s.reach {
			return true
		}
	}
	return false
}

// nearest is the place of the band's lines nearest p and whether one lies within 64 m
func (b *band) nearest(p pt) (pt, bool) {
	best, at := 64.0, pt{}
	x0, y0 := int(math.Floor(p.x/bandSquare)), int(math.Floor(p.y/bandSquare))
	for x := x0 - 2; x <= x0+2; x++ {
		for y := y0 - 2; y <= y0+2; y++ {
			for _, s := range b.segs[[2]int{x, y}] {
				q := segNearest(p, s.a, s.b)
				if d := q.dist(p); d < best {
					best, at = d, q
				}
			}
		}
	}
	return at, best < 64
}

// touches is whether any corner or the middle of a rectangle lies on the band
func (b *band) touches(r rect) bool {
	if b.within(r.mid) {
		return true
	}
	corners := r.corners()
	return slices.ContainsFunc(corners[:], b.within)
}

func segNearest(p, a, b pt) pt {
	d := b.sub(a)
	l := d.dot(d)
	if l == 0 {
		return a
	}
	return lerp(a, b, min(max(p.sub(a).dot(d)/l, 0), 1))
}

func segDist(p, a, b pt) float64 { return segNearest(p, a, b).dist(p) }

// wayBand are the window's ways a door faces: the carriageways on the ground with their
// pavements past them, each as wide as its section of the road table and its lanes say, and the
// ways to walk. A way in a tunnel is none, a house standing over it, nor is one on a bridge or
// an expressway: no door faces it.
func wayBand(all []mapfile.Feature, sections map[string]mapfile.Section) *band {
	pavement := &band{segs: map[[2]int][]bandSeg{}}
	for _, f := range all {
		set := func(k string) bool { return f.Tags[k] != "" && f.Tags[k] != "no" }
		if f.Shape != mapfile.Line || set("tunnel") || set("bridge") || fast[f.Tags["highway"]] {
			continue
		}
		var lanes, walk float64
		switch f.Kind() {
		case mapfile.Roadway, mapfile.Pedestrian:
			hw := f.Tags["highway"]
			s, ok := sections[hw]
			if !ok {
				continue
			}
			n := float64(s.Lanes)
			if v, err := strconv.ParseFloat(f.Tags["lanes"], 64); err == nil && v > 0 {
				n = v
			} else if f.Tags["oneway"] == "yes" {
				n = math.Ceil(n / 2)
			}
			lanes, walk = n*float64(s.Lane)/2, float64(s.Walk)
		case mapfile.Pavement, mapfile.Steps:
			walk = 1
		default:
			continue
		}
		for k := 1; k < len(f.Path); k++ {
			a, b := ptOf(f.Path[k-1]), ptOf(f.Path[k])
			pavement.add(bandSeg{a, b, lanes + walk})
		}
	}
	return pavement
}

// doorOf is where a rectangle's door lies on its outline: at the map's entrance on it, else in
// the middle of its side facing the nearest way, and whether the map told it
func doorOf(r rect, entrances []pt, ways *band) (pt, pt, bool) {
	corners := r.corners()
	best, near := pt{}, float64(entranceOn)
	for _, e := range entrances {
		for i := range corners {
			q := segNearest(e, corners[i], corners[(i+1)%4])
			if d := q.dist(e); d < near {
				best, near = q, d
			}
		}
	}
	if near < entranceOn {
		out := best.sub(r.mid)
		if math.Abs(out.dot(r.u))/r.hu > math.Abs(out.dot(r.v))/r.hv {
			out = r.u.mul(math.Copysign(1, out.dot(r.u)))
		} else {
			out = r.v.mul(math.Copysign(1, out.dot(r.v)))
		}
		return best, out, true
	}
	toward := pt{0, 1}
	if q, ok := ways.nearest(r.mid); ok && q.dist(r.mid) > 0 {
		toward = q.sub(r.mid).mul(1 / q.dist(r.mid))
	}
	side, most := 0, math.Inf(-1)
	for i := range corners {
		mid := lerp(corners[i], corners[(i+1)%4], 0.5)
		out := mid.sub(r.mid)
		if l := math.Hypot(out.x, out.y); l > 0 {
			if d := out.mul(1 / l).dot(toward); d > most {
				side, most = i, d
			}
		}
	}
	mid := lerp(corners[side], corners[(side+1)%4], 0.5)
	out := mid.sub(r.mid)
	return mid, out.mul(1 / math.Hypot(out.x, out.y)), false
}

// overlapping is how many rectangles overlap one of another building by more than a square metre
func overlapping(rs []rect, owners []int) int {
	grid := map[[2]int][]int{}
	for i, r := range rs {
		cs := r.corners()
		lo, hi := cs[0], cs[0]
		for _, c := range cs[1:] {
			lo, hi = pt{min(lo.x, c.x), min(lo.y, c.y)}, pt{max(hi.x, c.x), max(hi.y, c.y)}
		}
		x0, x1 := int(math.Floor(lo.x/bandSquare)), int(math.Floor(hi.x/bandSquare))
		y0, y1 := int(math.Floor(lo.y/bandSquare)), int(math.Floor(hi.y/bandSquare))
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				grid[[2]int{x, y}] = append(grid[[2]int{x, y}], i)
			}
		}
	}
	over := map[int]bool{}
	for _, ids := range grid {
		for a := range ids {
			for b := a + 1; b < len(ids); b++ {
				i, j := ids[a], ids[b]
				if owners[i] == owners[j] || over[i] && over[j] {
					continue
				}
				corners := rs[i].corners()
				if (shape{outer: corners[:]}).within(rs[j]) > 1 {
					over[i], over[j] = true, true
				}
			}
		}
	}
	return len(over)
}

func (t tally) report() {
	log.Printf("buildings: %d read, %d crossing the window's edge, %d under %d m², %d wings "+
		"under it", t.read, t.outside, t.tiny, leastArea, t.wingsDropped)
	log.Printf("landmarks: %d, the ground under the models of %d laid whole on their outlines, "+
		"under the others' as %d buildings' rectangles", t.landmarks, t.landmarksWhole,
		t.onLandmark)
	log.Printf("rows: %d pairs of buildings share a wall, %d of them lying two ways; %d "+
		"buildings in %d rows laid one way; %d pairs of adjoining buildings' rectangles stood "+
		"apart or one in the other, the worst by %.2f m, %d walls put on one line, %d pairs "+
		"left so, the worst by %.2f m", t.walls, t.askew, t.rowed, t.rows, t.apart, t.widest,
		t.joined, t.left, t.leftWidest)
	log.Printf("buildings: %d rectangles left out, under %g m wide or under %g m beside a "+
		"wider of their building; %d buildings under %g m wide laid as sheds", t.slender,
		leastWide, houseWide, t.sheds, houseWide)
	log.Printf("buildings off the ways: %d laid by the map over a way (no front of its street), "+
		"rectangles %d cut back, %d cut apart, %d wholly on a way; %d buildings with nothing "+
		"left standing", t.passages, t.cutBack, t.cutApart, t.offWay, t.gone)
	log.Printf("buildings: %d laid as %d rectangles, %d of them in wings; their outlines "+
		"%.0f m², their rectangles %.0f m² (%.1f %%)", t.kept, t.wings,
		t.split, t.area, t.laid, 100*t.laid/max(t.area, 1))
	log.Printf("buildings on their outlines: %d of the %d laid, %.0f m² (%.1f %% of the "+
		"outlines' area), with %d doors; no rectangle and yet laid as rectangles: %d %s, %d "+
		"%s, %d %s, %d %s", t.outlined, t.kept, t.outlinedArea,
		100*t.outlinedArea/max(t.area, 1), t.outlinedDoors,
		t.unoutlined[holed], unoutlinedNames[holed],
		t.unoutlined[crossed], unoutlinedNames[crossed],
		t.unoutlined[overlong], unoutlinedNames[overlong],
		t.unoutlined[onWay], unoutlinedNames[onWay])
	log.Printf("buildings: %d rectangles within another building's left out, %d overlap "+
		"another building's, %d reach onto a road's pavement; doors %d of the map's entrances, "+
		"%d laid facing a way, %d barred by another building; storeys told by the map %d, by "+
		"the table %d", t.nested, t.overlapNeighbour, t.overlapPavement, t.doorsOfMap,
		t.doorsLaid, t.doorsBarred, t.wings-t.defaulted, t.defaulted)
	log.Printf("doors: %d open onto what is walked, %d by a path laid to it, %.0f m of them "+
		"together, %d reach nothing walked within %g m, %d of them walled off it by other "+
		"buildings; %d wings take no door of their own", t.doorsOnto, t.doorsByPath, t.paths,
		t.doorsNoWalk, pathMost, t.doorsWalled, t.doorsWing)
	log.Printf("buildings by kind %v, by storeys %v", t.byTag, t.storeys)
	log.Printf("buildings: %d rectangles with a number of the map's", t.numbered)
	n := 0
	for _, k := range t.models {
		n += k
	}
	log.Printf("buildings: %d of the rectangles stand as models: %v", n, t.models)
}
