package main

import (
	"cmp"
	"fmt"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/kjkrol/gram/plugins/board/mapfile"
	"github.com/kjkrol/gram/plugins/roads/site"
)

// wayClass is what a strip of a way laid on the ground is for: a carriageway, a pavement or a
// footway, a pedestrian street, or a square
type wayClass uint8

const (
	carriageway wayClass = iota
	walkway
	pedestrianWay
	squareWay
	wayClasses
)

var wayClassNames = [wayClasses]string{"carriageway", "pavement or footway", "pedestrian street",
	"square"}

// wayStrip is a stretch of a way's strips of one class laid across a segment of its line, a
// convex outline, with the segment's centre line as its own
type wayStrip struct {
	quad  []pt
	a, b  pt
	class wayClass
	hw    string
	// a bridge's deck's
	deck bool
	// a car park's ground: walked, and nothing a building is kept off
	park bool
}

// wayIndex are the strips of the ways laid on the ground, filed by square of 32 m
type wayIndex struct {
	strips []wayStrip
	at     map[[2]int][]int
}

// how thin a strip along a way's centre line is taken to tell the length of the line within an
// outline, metres either side
const centreStrip = 0.25

// onGround tells a way laid on the ground: neither a bridge nor a tunnel, a passage under a
// building laid on the ground
func onGround(t map[string]string) bool {
	set := func(v string) bool { return v != "" && v != "no" }
	return !set(t["bridge"]) && (!set(t["tunnel"]) || t["tunnel"] == "building_passage")
}

// laidWays are the ways of the features laid on the ground, each segment's strips as the roads'
// table lays them across by its tags: the carriageway, the pavements by its kerbs, a
// pedestrian street's whole width, a footway's or a flight of steps'; a square's area whole.
// Their places are the features' taken by to. The streets are fitted to their fronts by
// these, before a network can be made of them; the buildings are laid off drawnWays.
func laidWays(all []feature, sections map[string]mapfile.Section, to func(pt) pt) *wayIndex {
	table := site.Table{Sections: sections}
	w := &wayIndex{at: map[[2]int][]int{}}
	for _, f := range all {
		t := f.Properties
		hw := t["highway"]
		if hw == "" || !onGround(t) {
			continue
		}
		if rings, ok := f.Geometry.Coordinates.([][][2]float64); ok {
			if hw == "pedestrian" && len(rings) > 0 {
				ring := make([]pt, 0, len(rings[0]))
				for _, c := range rings[0] {
					ring = append(ring, to(pt{c[0], c[1]}))
				}
				w.add(wayStrip{quad: ring, class: squareWay, hw: hw})
			}
			continue
		}
		line, ok := f.Geometry.Coordinates.([][2]float64)
		if !ok || len(line) < 2 {
			continue
		}
		var across site.Across
		switch {
		case hw == "footway" && t["footway"] == "crossing":
			continue
		case hw == "steps" || hw == "footway" || hw == "path":
			if across, ok = table.Walk(t, hw == "steps"); !ok {
				continue
			}
		default:
			var err error
			if across, err = table.Across(hw, t); err != nil {
				continue
			}
		}
		spans := spansOf(across)
		ps := make([]pt, len(line))
		for i, c := range line {
			ps[i] = pt{c[0], c[1]}
		}
		for k := 1; k < len(ps); k++ {
			a, b := ps[k-1], ps[k]
			l := a.dist(b)
			if l == 0 {
				continue
			}
			d := b.sub(a).mul(1 / l)
			// the map's right, positive across: the roads' table lays a strip's offset so
			right := pt{d.y, -d.x}
			for c, s := range spans {
				if s[0] >= s[1] {
					continue
				}
				// a joint along the line laid square, covering the bend's outer wedge
				var ea, eb float64
				if k > 1 {
					ea = max(-s[0], s[1])
				}
				if k < len(ps)-1 {
					eb = max(-s[0], s[1])
				}
				a0, b0 := a.sub(d.mul(ea)), b.add(d.mul(eb))
				quad := []pt{to(a0.add(right.mul(s[0]))), to(b0.add(right.mul(s[0]))),
					to(b0.add(right.mul(s[1]))), to(a0.add(right.mul(s[1])))}
				w.add(wayStrip{quad: quad, a: to(a), b: to(b), class: wayClass(c), hw: hw})
			}
		}
	}
	return w
}

// spansOf is how far across a way's strips of each class reach, the map's right positive; an
// empty span where it has none
func spansOf(a site.Across) [wayClasses][2]float64 {
	var out [wayClasses][2]float64
	for c := range out {
		out[c] = [2]float64{math.Inf(1), math.Inf(-1)}
	}
	for _, s := range a.Strips {
		var c wayClass
		switch s.Kind {
		case site.Lane, site.Track:
			c = carriageway
		case site.Pavement, site.Walkway, site.Flight:
			c = walkway
		case site.Pedestrian:
			c = pedestrianWay
		default:
			continue
		}
		lo, hi := float64(s.Offset-s.Width/2), float64(s.Offset+s.Width/2)
		out[c] = [2]float64{min(out[c][0], lo), max(out[c][1], hi)}
	}
	return out
}

func (w *wayIndex) add(s wayStrip) {
	i := len(w.strips)
	w.strips = append(w.strips, s)
	lo, hi := boxOf(s.quad)
	for x := int(math.Floor(lo.x / bandSquare)); x <= int(math.Floor(hi.x/bandSquare)); x++ {
		for y := int(math.Floor(lo.y / bandSquare)); y <= int(math.Floor(hi.y/bandSquare)); y++ {
			w.at[[2]int{x, y}] = append(w.at[[2]int{x, y}], i)
		}
	}
}

func boxOf(ps []pt) (pt, pt) {
	lo, hi := ps[0], ps[0]
	for _, p := range ps[1:] {
		lo, hi = pt{min(lo.x, p.x), min(lo.y, p.y)}, pt{max(hi.x, p.x), max(hi.y, p.y)}
	}
	return lo, hi
}

// near are the strips whose squares the box from lo to hi touches, each once
func (w *wayIndex) near(lo, hi pt) []int {
	var out []int
	for x := int(math.Floor(lo.x / bandSquare)); x <= int(math.Floor(hi.x/bandSquare)); x++ {
		for y := int(math.Floor(lo.y / bandSquare)); y <= int(math.Floor(hi.y/bandSquare)); y++ {
			out = append(out, w.at[[2]int{x, y}]...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// inConvex is how much of a shape lies within a convex outline, square metres
func inConvex(s shape, poly []pt) float64 {
	if ringSigned(poly) < 0 {
		poly = slices.Clone(poly)
		slices.Reverse(poly)
	}
	in := s
	for i := range poly {
		a, b := poly[i], poly[(i+1)%len(poly)]
		n := pt{b.y - a.y, a.x - b.x}
		in = in.clipped(half(n, n.dot(a)))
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

func ringSigned(r []pt) float64 {
	a, _, _, _, _, _ := ringMoments(r)
	return a
}

// centre is the thin strip along a strip's centre line that tells its length within an outline
func (s wayStrip) centre() []pt {
	d := s.b.sub(s.a)
	l := math.Hypot(d.x, d.y)
	if l == 0 {
		return nil
	}
	n := pt{-d.y, d.x}.mul(centreStrip / l)
	return []pt{s.a.sub(n), s.b.sub(n), s.b.add(n), s.a.add(n)}
}

// through is how long a stretch of the strips' centre lines of the classes runs within a shape,
// metres
func (w *wayIndex) through(s shape, classes ...wayClass) float64 {
	lo, hi := boxOf(s.outer)
	var l float64
	for _, i := range w.near(lo, hi) {
		st := w.strips[i]
		if !slices.Contains(classes, st.class) || st.class == squareWay {
			continue
		}
		if c := st.centre(); c != nil {
			l += inConvex(s, c) / (2 * centreStrip)
		}
	}
	return l
}

// onWays is how much of a shape lies on the strips of each class, square metres, with the
// highway of the strip it lies on most
func (w *wayIndex) onWays(s shape) ([wayClasses]float64, [wayClasses]string) {
	var area [wayClasses]float64
	var most [wayClasses]float64
	var hw [wayClasses]string
	lo, hi := boxOf(s.outer)
	for _, i := range w.near(lo, hi) {
		st := w.strips[i]
		if st.park {
			continue
		}
		var a float64
		if st.class == squareWay {
			a = inSquare(s, st.quad)
		} else {
			a = inConvex(s, st.quad)
		}
		area[st.class] += a
		if a > most[st.class] {
			most[st.class], hw[st.class] = a, st.hw
		}
	}
	return area, hw
}

// inSquare is how much of a convex shape lies within a square's outline, which may be concave
func inSquare(s shape, ring []pt) float64 {
	return inConvex(shape{outer: ring}, s.outer)
}

// shapeOfRing is a feature's outline as a shape
func shapeOfRing(rings [][][2]float64) shape {
	var s shape
	for k, r := range rings {
		ring := make([]pt, 0, len(r))
		for _, c := range r {
			ring = append(ring, pt{c[0], c[1]})
		}
		if n := len(ring); n > 1 && ring[0] == ring[n-1] {
			ring = ring[:n-1]
		}
		if k == 0 {
			s.outer = ring
		} else {
			s.holes = append(s.holes, ring)
		}
	}
	return s
}

// what of a building on a way the audit counts: square metres on it, and metres of a centre line
// through it
const (
	auditOn      = 1.0
	auditThrough = 2.0
)

// auditEntry is a building of the window found on a way
type auditEntry struct {
	id         string
	at         pt
	area       float64
	on         [wayClasses]float64
	hw         [wayClasses]string
	through    float64
	mapOn      [wayClasses]float64
	mapThrough float64
	tags       string
}

// auditBuildings logs how many of the laid buildings reach onto the ways laid on the ground,
// by class, and whether the map's own outline does too; every one of them, the largest first,
// where list. Places are the window's: metres east and south of its north-west corner.
func auditBuildings(all []feature, outlines map[string]outline, ways *wayIndex, height float64,
	list bool) {
	byOwner := map[string]*auditEntry{}
	var order []string
	for _, f := range all {
		rings, ok := f.Geometry.Coordinates.([][][2]float64)
		if !ok || f.Properties["building"] == "" {
			continue
		}
		owner := ownerOf(f.ID)
		e := byOwner[owner]
		if e == nil {
			e = &auditEntry{id: owner}
			byOwner[owner] = e
			order = append(order, owner)
		}
		s := shapeOfRing(rings)
		m := s.moments()
		e.area += m.a
		on, hw := ways.onWays(s)
		for c := range on {
			e.on[c] += on[c]
			if hw[c] != "" && on[c] > 0 {
				e.hw[c] = hw[c]
			}
		}
		e.through += ways.through(s, carriageway)
		e.at = pt{m.cx, height - m.cy}
	}
	var n [wayClasses]int
	var mapN [wayClasses]int
	var through, mapThrough int
	var found []*auditEntry
	for _, id := range order {
		e := byOwner[id]
		if o, ok := outlines[id]; ok {
			e.mapOn, _ = ways.onWays(o.shape)
			e.mapThrough = ways.through(o.shape, carriageway)
			e.tags = o.tags
		}
		hit := false
		for c := range e.on {
			if e.on[c] > auditOn {
				n[c]++
				hit = true
				if e.mapOn[c] > auditOn {
					mapN[c]++
				}
			}
		}
		if e.through >= auditThrough {
			through++
			if e.mapThrough >= auditThrough {
				mapThrough++
			}
		}
		if hit {
			found = append(found, e)
		}
	}
	log.Printf("audit: of %d buildings, on a carriageway %d (the map's outline too %d), a "+
		"carriageway's centre line %g m or more through %d (the map's %d), on a pavement or a "+
		"footway %d (%d), on a pedestrian street %d (%d), on a square %d (%d)", len(order),
		n[carriageway], mapN[carriageway], auditThrough, through, mapThrough, n[walkway],
		mapN[walkway], n[pedestrianWay], mapN[pedestrianWay], n[squareWay], mapN[squareWay])
	if !list {
		return
	}
	slices.SortFunc(found, func(a, b *auditEntry) int { return -cmp.Compare(a.area, b.area) })
	for _, e := range found {
		var parts []string
		for c := range e.on {
			if e.on[c] > auditOn {
				whose := "the rectangle alone"
				if e.mapOn[c] > auditOn {
					whose = fmt.Sprintf("the map's outline %.0f m²", e.mapOn[c])
				}
				parts = append(parts, fmt.Sprintf("%s %s %.0f m² (%s)", wayClassNames[c],
					e.hw[c], e.on[c], whose))
			}
		}
		log.Printf("audit: %s at %.0f,%.0f, %.0f m², centre line %.1f m (map %.1f m), %s%s",
			e.id, e.at.x, e.at.y, e.area, e.through, e.mapThrough, strings.Join(parts, "; "),
			e.tags)
	}
}

// outline is a building's own outline in the map, with its kind told as the audit lists it
type outline struct {
	shape shape
	tags  string
}

// ownerOf is the map's building a laid rectangle's id names
func ownerOf(id string) string {
	parts := strings.SplitN(id, "/", 4)
	if len(parts) < 3 {
		return id
	}
	return strings.Join(parts[:3], "/")
}
