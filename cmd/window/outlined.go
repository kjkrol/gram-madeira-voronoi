package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
)

// The buildings standing on their own outlines, walls of bays set along them (the game's
// kinds of a kit): under tiles, and under a flat roof
const (
	tenementTag = "tenement"
	slabTag     = "slab"
)

// An outline a building stands on, metres: corners nearer each other than cornerApart are
// one, one nearer the line of its neighbours than cornerOff is none, a corner within
// squareOff of a right angle (its cosine) is square, and of an outline cut off the ways at
// least outlineKept is left.
const (
	cornerApart = 0.3
	cornerOff   = 0.12
	squareOff   = 0.05
	outlineKept = 0.7
	// how much of an outline on a way's strip is none, square metres, and how far off the
	// strip it is cut back: the bake tells a building by a single place of it on a carriageway
	outlineOn    = 1e-6
	outlineClear = 0.02
)

// why a building whose outline is no rectangle stands as rectangles all the same
type unoutlined int

const (
	holed unoutlined = iota
	crossed
	overlong
	onWay
	unoutlinedWhys
)

var unoutlinedNames = [unoutlinedWhys]string{"with a courtyard", "an outline crossing itself",
	"longer than the world holds", "left too little of off the ways"}

// tidied is a ring without its closing corner, its corners that are none left out
func tidied(ring []pt) []pt {
	r := slices.Clone(ring)
	if len(r) > 1 && r[0].dist(r[len(r)-1]) < 1e-6 {
		r = r[:len(r)-1]
	}
	for again := true; again && len(r) > 3; {
		again = false
		for i, p := range r {
			a, b := r[(i+len(r)-1)%len(r)], r[(i+1)%len(r)]
			if p.dist(b) < cornerApart || segDist(p, a, b) < cornerOff {
				r = slices.Delete(r, i, i+1)
				again = true
				break
			}
		}
	}
	return r
}

// rectangular reports whether a ring is a rectangle
func rectangular(r []pt) bool {
	if len(r) != 4 {
		return false
	}
	for i, p := range r {
		a, b := r[(i+1)%4].sub(p), r[(i+3)%4].sub(p)
		la, lb := math.Hypot(a.x, a.y), math.Hypot(b.x, b.y)
		if la == 0 || lb == 0 || math.Abs(a.dot(b)) > squareOff*la*lb {
			return false
		}
	}
	return true
}

// simple reports whether no two sides of a ring cross
func simple(r []pt) bool {
	n := len(r)
	for i := 0; i < n; i++ {
		a, b := r[i], r[(i+1)%n]
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue
			}
			c, d := r[j], r[(j+1)%n]
			if cross(b.sub(a), c.sub(a))*cross(b.sub(a), d.sub(a)) < 0 &&
				cross(d.sub(c), a.sub(c))*cross(d.sub(c), b.sub(c)) < 0 {
				return false
			}
		}
	}
	return true
}

// spans is how long and how wide the box round a ring along its longest side is
func spans(r []pt) (float64, float64) {
	var long pt
	for i, p := range r {
		if d := r[(i+1)%len(r)].sub(p); d.dot(d) > long.dot(long) {
			long = d
		}
	}
	u := long.mul(1 / math.Hypot(long.x, long.y))
	v := pt{-u.y, u.x}
	lo, hi := pt{math.Inf(1), math.Inf(1)}, pt{math.Inf(-1), math.Inf(-1)}
	for _, p := range r {
		lo = pt{min(lo.x, u.dot(p)), min(lo.y, v.dot(p))}
		hi = pt{max(hi.x, u.dot(p)), max(hi.y, v.dot(p))}
	}
	return hi.x - lo.x, hi.y - lo.y
}

// off is a ring cut back off the ways' strips, each along the side of the strip that leaves
// the most of the ring; false where it lies on one still after cutsMost cuts
func (w *wayIndex) off(ring []pt) ([]pt, bool) {
	for range cutsMost {
		lo, hi := boxOf(ring)
		var on *wayStrip
		most := outlineOn
		for _, i := range w.near(lo, hi) {
			st := &w.strips[i]
			if st.class == squareWay || st.park {
				continue
			}
			if a := inConvex(shape{outer: ring}, st.quad); a > most {
				on, most = st, a
			}
		}
		if on == nil {
			return ring, true
		}
		quad := on.quad
		if ringSigned(quad) < 0 {
			quad = slices.Clone(quad)
			slices.Reverse(quad)
		}
		var best []pt
		var kept float64
		for i, a := range quad {
			b := quad[(i+1)%len(quad)]
			l := a.dist(b)
			if l == 0 {
				continue
			}
			// the strip lies on this side's left: what is on its right is off it
			n := pt{a.y - b.y, b.x - a.x}.mul(1 / l)
			if cut := tidied(clipRing(ring, half(n, n.dot(a)-outlineClear))); len(cut) >= 3 {
				if area := ringArea(cut); area > kept {
					best, kept = cut, area
				}
			}
		}
		if best == nil {
			return nil, false
		}
		ring = best
	}
	return nil, false
}

// outlined is the outline a building stands on where that is no rectangle, off the ways; why
// says what keeps one that is none standing as rectangles
func (h *houses) outlined(b building, ways *wayIndex) (ring []pt, why unoutlined, ok bool) {
	ring = tidied(b.shape.outer)
	switch {
	case len(ring) < 3 || rectangular(ring) && len(b.wings) < 2:
		return nil, unoutlinedWhys, false
	case len(b.shape.holes) > 0:
		return nil, holed, false
	case !simple(ring):
		return nil, crossed, false
	}
	whole := ringArea(ring)
	if ring, ok = ways.off(ring); !ok || !simple(ring) || ringArea(ring) < outlineKept*whole ||
		ringArea(ring) < leastArea {
		return nil, onWay, false
	}
	if l, w := spans(ring); l > longest || w > longest {
		return nil, overlong, false
	}
	return ring, 0, true
}

// onRing is the place on a ring nearest p
func onRing(ring []pt, p pt) pt {
	best, d := ring[0], math.Inf(1)
	for i, a := range ring {
		if q := segNearest(p, a, ring[(i+1)%len(ring)]); q.dist(p) < d {
			best, d = q, q.dist(p)
		}
	}
	return best
}

// features are a building standing on its outline and its doors, as the level's file has
// them: the outline tagged with its kind and storeys, an entrance a door
func (h *houses) ringFeatures(id, tag string, storeys int, at address, ring, doors []pt,
) []feature {
	coords := make([][2]float64, 0, len(ring)+1)
	for _, c := range append(slices.Clone(ring), ring[0]) {
		coords = append(coords, h.place(c.vec()))
	}
	tags := map[string]string{"building": tag, "building:levels": strconv.Itoa(storeys)}
	if at.number != "" {
		tags["addr:housenumber"] = at.number
	}
	if at.street != "" {
		tags["addr:street"] = at.street
	}
	out := []feature{{"Feature", id, tags, geometry{"Polygon", [][][2]float64{coords}}}}
	var laid []pt
	for _, d := range doors {
		d = onRing(ring, d)
		if slices.ContainsFunc(laid, func(o pt) bool { return o.dist(d) < doorsApart }) {
			continue
		}
		laid = append(laid, d)
		name := "entrance/" + id[len("building/"):]
		if len(laid) > 1 {
			name = fmt.Sprintf("%s/%d", name, len(laid))
		}
		out = append(out, feature{"Feature", name, map[string]string{"entrance": "yes"},
			geometry{"Point", h.place(d.vec())}})
	}
	return out
}

// how near each other two doors of a building standing on its outline are one, metres
const doorsApart = 3.2
