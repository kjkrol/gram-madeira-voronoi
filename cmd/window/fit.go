package main

import (
	"fmt"
	"log"
	"maps"
	"math"
	"slices"
	"strconv"

	"github.com/kjkrol/gram/plugins/board/mapfile"
)

// A street is fitted to the room its buildings leave it, metres: how near a front a strip of
// it may come, how far to either side a front is looked for, how far apart along it, the
// narrowest a carriageway and one of its lanes is laid, a pavement's width where the table's
// does not fit, and the shortest stretch that keeps a section of its own
const (
	fitClear    = 0.3
	fitReach    = 14.0
	fitStep     = 2.0
	fitCarriage = 2.5
	fitLane     = 2.5
	fitWalk     = 1.2
	fitShort    = 12.0
	// a front nearer a street's side than its pavement and its verge reach and this past
	// them fronts the street there: the street has no verge, the room a paved apron
	fitFronted = 4.0
)

// the sections a fitted street takes past its highway's own, named by the tag the table reads
// a highway's kind from: in town no verge, narrow a pavement of fitWalk beside
const (
	townKind   = "town"
	narrowKind = "narrow"
)

// tableWalks leaves out the pavements the map draws as lines of their own beside a street and
// lays one by each kerb with room for it, where the map says the street has one there
var tableWalks bool

// fronts are the edges of areas' outlines, filed by square
type fronts struct {
	side float64
	at   map[[2]int][][2]pt
}

func frontsOf(all []feature, is func(map[string]string) bool) *fronts {
	f := &fronts{side: 16, at: map[[2]int][][2]pt{}}
	for _, b := range all {
		rings, ok := b.Geometry.Coordinates.([][][2]float64)
		if !ok || !is(b.Properties) {
			continue
		}
		for _, r := range rings {
			for i := 1; i < len(r); i++ {
				a, c := pt{r[i-1][0], r[i-1][1]}, pt{r[i][0], r[i][1]}
				x0, x1 := f.sq(min(a.x, c.x)), f.sq(max(a.x, c.x))
				y0, y1 := f.sq(min(a.y, c.y)), f.sq(max(a.y, c.y))
				for y := y0; y <= y1; y++ {
					for x := x0; x <= x1; x++ {
						f.at[[2]int{x, y}] = append(f.at[[2]int{x, y}], [2]pt{a, c})
					}
				}
			}
		}
	}
	return f
}

// walled reports whether an area is a building, whose walls narrow a street; paved whether it
// is one, a square or a car park, any of which fronts a street with no verge before it
func walled(t map[string]string) bool { return t["building"] != "" }

func paved(t map[string]string) bool {
	return walled(t) || t["highway"] == "pedestrian" || t["amenity"] == "parking"
}

func (f *fronts) sq(v float64) int { return int(math.Floor(v / f.side)) }

// room is how far from p the nearest front stands along the unit way n, fitReach where none
// does within it
func (f *fronts) room(p, n pt) float64 {
	best := fitReach
	q := p.add(n.mul(fitReach))
	for y := f.sq(min(p.y, q.y)); y <= f.sq(max(p.y, q.y)); y++ {
		for x := f.sq(min(p.x, q.x)); x <= f.sq(max(p.x, q.x)); x++ {
			for _, e := range f.at[[2]int{x, y}] {
				d := e[1].sub(e[0])
				den := n.x*d.y - n.y*d.x
				if den == 0 {
					continue
				}
				w := e[0].sub(p)
				t := (w.x*d.y - w.y*d.x) / den
				u := (w.x*n.y - w.y*n.x) / den
				if t >= 0 && u >= 0 && u <= 1 {
					best = min(best, t)
				}
			}
		}
	}
	return best
}

// fit is how a stretch of a street lies across: its section's kind past the highway's own, its
// lanes and its carriageway's width where the fronts narrow it (0, the table's), and the kerbs
// a pavement lies by, the map's left first
type fit struct {
	kind  string
	lanes int
	width float64
	walks [2]bool
}

// fittedStreet tells a street the window fits to its buildings, with its section: one the
// table gives a pavement or a verge, on the ground
func fittedStreet(f feature, sections map[string]mapfile.Section) (mapfile.Section, bool) {
	t := f.Properties
	if _, ok := f.Geometry.Coordinates.([][2]float64); !ok {
		return mapfile.Section{}, false
	}
	off := func(v string) bool { return v != "" && v != "no" }
	if off(t["bridge"]) || off(t["tunnel"]) || t["junction"] != "" {
		return mapfile.Section{}, false
	}
	s, ok := sections[t["highway"]]
	if !ok || s.Lanes == 0 || s.Walk == 0 && s.Verge == 0 {
		return mapfile.Section{}, false
	}
	switch t["highway"] {
	case "pedestrian", "track", "trunk", "trunk_link", "motorway", "motorway_link":
		return mapfile.Section{}, false
	}
	return s, true
}

// wanted is the lanes, the carriageway's width and the pavements a street's tags and its
// section give it before any front is looked at, as the roads' table reads them
func wanted(t map[string]string, s mapfile.Section) (lanes int, width float64, walks [2]bool) {
	lanes = max(1, s.Lanes)
	if n, err := strconv.Atoi(t["lanes"]); err == nil && n >= 1 {
		lanes = n
	} else if t["oneway"] == "yes" || t["oneway"] == "-1" {
		lanes = max(1, s.Lanes/2)
	}
	width = float64(lanes) * float64(s.Lane)
	for _, key := range []string{"width", "est_width"} {
		if w, err := strconv.ParseFloat(t[key], 64); err == nil && w >= 2 && w <= 30 {
			width = w
			break
		}
	}
	on := s.Walk > 0 && s.Sidewalk != "no"
	walks = [2]bool{on && s.Sidewalk != "right", on && s.Sidewalk != "left"}
	switch t["sidewalk"] {
	case "both", "yes":
		walks = [2]bool{true, true}
	case "left":
		walks = [2]bool{true, false}
	case "right":
		walks = [2]bool{false, true}
	case "no", "none":
		walks = [2]bool{}
	case "separate":
		walks = [2]bool{tableWalks, tableWalks}
	}
	said := func(v string, was bool) bool {
		switch v {
		case "yes":
			return true
		case "no", "none":
			return false
		case "separate":
			return tableWalks
		}
		return was
	}
	walks[0] = said(t["sidewalk:left"], said(t["sidewalk:both"], walks[0]))
	walks[1] = said(t["sidewalk:right"], said(t["sidewalk:both"], walks[1]))
	if s.Walk <= 0 {
		walks = [2]bool{}
	}
	return lanes, width, walks
}

// fitOf is how a stretch with so much room to its left and to its right lies across, the
// paved room the least room a building, a square or a car park leaves it
func fitOf(t map[string]string, s mapfile.Section, room, pavedRoom [2]float64) fit {
	lanes, width, walks := wanted(t, s)
	out := fit{walks: walks}
	half := width / 2
	if least := min(room[0], room[1]) - fitClear; least < half {
		half = max(math.Floor(least*8)/8, fitCarriage/2)
		out.width = 2 * half
		out.lanes = min(lanes, max(1, int(2*half/fitLane)))
	}
	walk := float64(s.Walk)
	for k := range walks {
		switch {
		case !walks[k] || room[k] >= half+walk+fitClear:
		case room[k] >= half+fitWalk+fitClear:
			out.kind = narrowKind
		default:
			out.walks[k] = false
		}
	}
	if out.kind == narrowKind {
		return out
	}
	for k := range walks {
		side := half + float64(s.Verge) + fitClear
		if out.walks[k] {
			side += walk
		}
		if s.Verge > 0 && min(room[k], pavedRoom[k]) < side+fitFronted {
			out.kind = townKind
		}
	}
	return out
}

// fitStreets cuts the window's streets where the room between the walls changes and tags each
// stretch with what fits there: a carriageway no wider than its fronts leave it, a pavement by
// a kerb with room for one, a verge where both have theirs. It gives the sections the tags name
// past the table's own.
func fitStreets(all, walls []feature, sections map[string]mapfile.Section) (
	[]feature, map[string]mapfile.Section) {
	fr, pv := frontsOf(walls, walled), frontsOf(append(slices.Clone(all), walls...), paved)
	out := make([]feature, 0, len(all))
	more := maps.Clone(sections)
	var whole, town, narrow, squeezed, bare float64
	for _, f := range all {
		s, ok := fittedStreet(f, sections)
		if !ok {
			out = append(out, f)
			continue
		}
		line := f.Geometry.Coordinates.([][2]float64)
		hw := f.Properties["highway"]
		ts := townSection(s)
		more[hw+"/"+townKind] = ts
		ts.Walk = fitWalk
		more[hw+"/"+narrowKind] = ts
		rooms := make([][2]float64, len(line)-1)
		paveds := make([][2]float64, len(line)-1)
		lens := make([]float64, len(line)-1)
		for k := range rooms {
			a, b := pt{line[k][0], line[k][1]}, pt{line[k+1][0], line[k+1][1]}
			rooms[k], paveds[k], lens[k] = roomAlong(fr, a, b), roomAlong(pv, a, b), a.dist(b)
		}
		// runs of segments lying across alike, a short one joined to the one before it
		type run struct {
			from, to    int
			room, paved [2]float64
			length      float64
		}
		var runs []run
		for k := range rooms {
			r := run{k, k + 1, rooms[k], paveds[k], lens[k]}
			if n := len(runs); n > 0 {
				last := &runs[n-1]
				if fitOf(f.Properties, s, last.room, last.paved) ==
					fitOf(f.Properties, s, r.room, r.paved) || last.length < fitShort {
					last.to, last.length = r.to, last.length+r.length
					last.room = [2]float64{min(last.room[0], r.room[0]),
						min(last.room[1], r.room[1])}
					last.paved = [2]float64{min(last.paved[0], r.paved[0]),
						min(last.paved[1], r.paved[1])}
					continue
				}
			}
			runs = append(runs, r)
		}
		if n := len(runs); n > 1 && runs[n-1].length < fitShort {
			last := runs[n-1]
			runs = runs[:n-1]
			prev := &runs[n-2]
			prev.to, prev.length = last.to, prev.length+last.length
			prev.room = [2]float64{min(prev.room[0], last.room[0]), min(prev.room[1], last.room[1])}
			prev.paved = [2]float64{min(prev.paved[0], last.paved[0]),
				min(prev.paved[1], last.paved[1])}
		}
		for k, r := range runs {
			ft := fitOf(f.Properties, s, r.room, r.paved)
			tags := maps.Clone(f.Properties)
			for _, key := range []string{"sidewalk:left", "sidewalk:right", "sidewalk:both"} {
				delete(tags, key)
			}
			tags["sidewalk"] = sidewalkOf(ft.walks)
			delete(tags, hw)
			if ft.kind != "" {
				tags[hw] = ft.kind
			}
			if ft.width > 0 {
				delete(tags, "est_width")
				tags["width"] = strconv.FormatFloat(ft.width, 'f', -1, 64)
				tags["lanes"] = strconv.Itoa(ft.lanes)
				squeezed += r.length
			}
			switch {
			case ft.kind == townKind:
				town += r.length
			case ft.kind == narrowKind:
				narrow += r.length
			}
			if !ft.walks[0] && !ft.walks[1] {
				bare += r.length
			}
			whole += r.length
			id := f.ID
			if len(runs) > 1 {
				id = fmt.Sprintf("%s:%d", f.ID, k+1)
			}
			out = append(out, feature{"Feature", id, tags,
				geometry{"LineString", line[r.from : r.to+1]}})
		}
	}
	log.Printf("streets fitted to their fronts: %.1f km, %.1f km without a verge, %.1f km "+
		"with narrow pavements, %.1f km with none, %.1f km with a narrowed carriageway",
		whole/1000, town/1000, narrow/1000, bare/1000, squeezed/1000)
	return out, more
}

// townSection is a highway's section in town: no verge between its pavement and the fronts
func townSection(s mapfile.Section) mapfile.Section {
	s.Verge = 0
	return s
}

// sidewalkOf is the map's word for the kerbs a pavement lies by, its left first
func sidewalkOf(walks [2]bool) string {
	switch walks {
	case [2]bool{true, true}:
		return "both"
	case [2]bool{true, false}:
		return "left"
	case [2]bool{false, true}:
		return "right"
	}
	return "no"
}

// roomAlong is the least room the fronts leave a segment to its left and to its right as the
// map lies, looked for every fitStep along it
func roomAlong(fr *fronts, a, b pt) [2]float64 {
	room := [2]float64{fitReach, fitReach}
	l := a.dist(b)
	if l == 0 {
		return room
	}
	d := b.sub(a).mul(1 / l)
	left := pt{-d.y, d.x}
	n := max(int(math.Ceil(l/fitStep)), 1)
	for k := 0; k <= n; k++ {
		p := lerp(a, b, float64(k)/float64(n))
		room[0] = min(room[0], fr.room(p, left))
		room[1] = min(room[1], fr.room(p, left.mul(-1)))
	}
	return room
}
