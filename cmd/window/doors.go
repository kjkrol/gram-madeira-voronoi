package main

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// How a door comes to stand before what is walked, metres: how far before its sill walked
// ground lies for the door to open onto it, how far before it no bridge's deck stands, the
// longest a path is laid from a sill to what is
// walked and how many ways round the sill it is looked for, how far onto it the path's end
// lies, how wide the path is and how far apart along it what it may not cross is looked for.
const (
	doorOnto  = 0.6
	doorDeck  = 6.0
	pathMost  = 40.0
	pathWays  = 32
	pathOnto  = 0.5
	pathWide  = 1.2
	pathEvery = 0.4
)

// fast are the highways no door opens onto and no path is laid to: an expressway's
var fast = map[string]bool{
	"motorway":      true,
	"motorway_link": true,
	"trunk":         true,
	"trunk_link":    true,
}

// walked is whether a strip is walked: a pavement, a footway, a pedestrian street, a square,
// and a street's carriageway on the ground, which a street with no pavement is walked by; an
// expressway's and a bridge's deck are not
func (s *wayStrip) walked() bool { return !s.deck && (s.class != carriageway || !fast[s.hw]) }

// walkedAt is whether what lies over p is walked, and whether anything of the ways does: what
// is not walked before what is
func (w *wayIndex) walkedAt(p pt) (walked, any bool) {
	for _, i := range w.near(p, p) {
		st := &w.strips[i]
		if !ringHolds(st.quad, p) {
			continue
		}
		if !st.walked() {
			return false, true
		}
		walked, any = true, true
	}
	return walked, any
}

// deckAt is whether a bridge's deck stands over p, or within deckClear of it
func (w *wayIndex) deckAt(p pt) bool {
	for _, i := range w.near(p, p) {
		if st := &w.strips[i]; st.deck && ringHolds(st.quad, p) {
			return true
		}
	}
	return false
}

// facesDeck is whether a bridge's deck stands within doorDeck before a sill at p leading out
func (w *wayIndex) facesDeck(p, out pt) bool {
	for t := 0.0; t <= doorDeck; t += 0.5 {
		if w.deckAt(p.add(out.mul(t))) {
			return true
		}
	}
	return false
}

// opensOnto is whether walked ground lies within doorOnto before a sill at p leading out,
// nothing else of the ways before it
func (w *wayIndex) opensOnto(p, out pt) bool {
	for t := 0.1; t <= doorOnto+1e-9; t += 0.1 {
		if walked, ok := w.walkedAt(p.add(out.mul(t))); ok {
			return walked
		}
	}
	return false
}

// walksNear are the places of what is walked within reach of p a path may be laid to: the
// nearest of them each way round p, a pathWays-th of a turn each, from the nearest on
func (w *wayIndex) walksNear(p pt, reach float64) []pt {
	type found struct {
		at  pt
		far float64
	}
	var ways [pathWays]found
	for _, i := range w.near(pt{p.x - reach, p.y - reach}, pt{p.x + reach, p.y + reach}) {
		st := &w.strips[i]
		if !st.walked() || len(st.quad) < 3 {
			continue
		}
		for k := range st.quad {
			q := segNearest(p, st.quad[k], st.quad[(k+1)%len(st.quad)])
			d := q.dist(p)
			if d >= reach || w.deckAt(q) {
				continue
			}
			turn := math.Atan2(q.y-p.y, q.x-p.x)/(2*math.Pi) + 0.5
			way := min(int(turn*pathWays), pathWays-1)
			if ways[way].far == 0 || d < ways[way].far {
				ways[way] = found{q, max(d, 1e-9)}
			}
		}
	}
	all := make([]found, 0, pathWays)
	for _, f := range ways {
		if f.far > 0 {
			all = append(all, f)
		}
	}
	slices.SortFunc(all, func(a, b found) int { return cmpFloat(a.far, b.far) })
	out := make([]pt, len(all))
	for i, f := range all {
		out[i] = f.at
	}
	return out
}

// pathOf is the path from a sill at p leading out to what is walked nearest it: straight out
// of the door past doorClear, then straight to the nearest place of it the path reaches clear
// of every building, of every expressway and of every bridge, its end pathOnto onto what it
// meets; with its length, false where none is reached within pathMost
func pathOf(p, out pt, ways *wayIndex, idx rectIndex, ls []laidRect) ([]pt, float64, bool) {
	s := p.add(out.mul(doorClear))
	side := pt{-out.y, out.x}
	for _, q := range ways.walksNear(s, pathMost) {
		d := q.sub(s)
		l := math.Hypot(d.x, d.y)
		if l < 1e-6 {
			return []pt{p, s.add(out.mul(pathOnto))}, doorClear, true
		}
		dir := d.mul(1 / l)
		across := pt{-dir.y, dir.x}
		clear := true
		for t := 0.0; t < l && clear; t += pathEvery {
			m := s.add(dir.mul(t))
			if walked, ok := ways.walkedAt(m); ok && !walked {
				clear = false
			}
			for _, k := range [3]float64{-pathWide / 2, 0, pathWide / 2} {
				clear = clear && !idx.hit(m.add(across.mul(k)), -1, ls)
			}
		}
		if !clear {
			continue
		}
		end := q.add(dir.mul(pathOnto))
		// straight on from the door, the path has no bend
		if math.Abs(dir.dot(side)) < 0.05 && dir.dot(out) > 0 {
			return []pt{p, end}, doorClear + l, true
		}
		return []pt{p, s, end}, doorClear + l, true
	}
	return nil, 0, false
}

// doorway is where a rectangle's door stands, the way out of it and whether the map told it
type doorway struct {
	at, out pt
	ofMap   bool
	barred  bool
}

// doorway is the door of the i-th rectangle: the map's entrance on it; else in the middle of a
// wall no building and no bridge's deck stands before, the one with walked ground before its
// sill, else the one whose path to what is walked is the shortest, the wall facing the nearest
// way first; with no such wall, in the one facing the nearest way. Barred, another building
// stands before it.
func (h *houses) doorway(i int, ls []laidRect, idx rectIndex, ways *wayIndex) doorway {
	r := ls[i].r
	bars := func(at, out pt) bool {
		return idx.hit(at.add(out.mul(doorClear)), i, ls) || idx.hit(r.mid, i, ls)
	}
	first, out, ofMap := doorOf(r, h.entrances, h.ways)
	if ofMap {
		return doorway{first, out, true, bars(first, out)}
	}
	corners := r.corners()
	type wall struct {
		at, out pt
		faces   float64
	}
	walls := make([]wall, 0, 4)
	for k := range corners {
		mid := lerp(corners[k], corners[(k+1)%4], 0.5)
		o := mid.sub(r.mid)
		l := math.Hypot(o.x, o.y)
		if l == 0 {
			continue
		}
		o = o.mul(1 / l)
		walls = append(walls, wall{mid, o, o.dot(out)})
	}
	slices.SortStableFunc(walls, func(a, b wall) int { return cmpFloat(b.faces, a.faces) })
	walls = slices.DeleteFunc(walls, func(w wall) bool {
		return bars(w.at, w.out) || ways.facesDeck(w.at, w.out)
	})
	for _, w := range walls {
		if ways.opensOnto(w.at, w.out) {
			return doorway{at: w.at, out: w.out}
		}
	}
	best, short := -1, math.Inf(1)
	for k, w := range walls {
		if _, l, ok := pathOf(w.at, w.out, ways, idx, ls); ok && l < short {
			best, short = k, l
		}
	}
	switch {
	case best >= 0:
		return doorway{at: walls[best].at, out: walls[best].out}
	case len(walls) > 0:
		return doorway{at: walls[0].at, out: walls[0].out}
	}
	return doorway{first, out, false, bars(first, out)}
}

// pathFeature is a path from a door as a pavement's line of the level, pathWide wide
func pathFeature(id string, path []pt, place func(pt) [2]float64) feature {
	line := make([][2]float64, len(path))
	for i, p := range path {
		line[i] = place(p)
	}
	return feature{"Feature", "path/" + strings.TrimPrefix(id, "building/"),
		map[string]string{
			"highway": "footway",
			"footway": "sidewalk",
			"width":   strconv.FormatFloat(pathWide, 'f', 1, 64),
		}, geometry{"LineString", line}}
}

// doorways are the doors of the rectangles laid and which of them stand: the map's, and every
// one opening onto what is walked; of a building with none of those, the one of its rectangles'
// whose path to what is walked is the shortest. A wing takes no door of its own.
func (h *houses) doorways(ls []laidRect, idx rectIndex, ways *wayIndex) ([]doorway, []bool) {
	ds, stands := make([]doorway, len(ls)), make([]bool, len(ls))
	best, short, has := map[int]int{}, map[int]float64{}, map[int]bool{}
	for i, l := range ls {
		if l.tag == shedTag || l.landmark {
			continue
		}
		d := h.doorway(i, ls, idx, ways)
		ds[i] = d
		switch {
		case d.barred:
			continue
		case d.ofMap || ways.opensOnto(d.at, d.out):
			stands[i], has[l.owner] = true, true
			continue
		}
		long := math.Inf(1)
		if _, far, ok := pathOf(d.at, d.out, ways, idx, ls); ok {
			long = far
		}
		if _, ok := best[l.owner]; !ok || long < short[l.owner] {
			best[l.owner], short[l.owner] = i, long
		}
	}
	for owner, i := range best {
		stands[i] = !has[owner]
	}
	return ds, stands
}
