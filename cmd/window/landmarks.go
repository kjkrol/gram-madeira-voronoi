package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

// landmark is a thing of the map standing as a model of its own, made on the map's outline
// (madeira/models/landmarks.py) and stood by a line of the game's board: the map's element,
// the model's name, and the way the model's length runs, degrees from the east towards the
// south, within a quarter turn of the east: of the four ways the outline's walls run, the
// nearest. Its ground is laid as a building's, on its outline whole where that lies off the
// ways, else in rectangles off them.
type landmark struct {
	element string
	tag     string
	toward  float64
}

// the cathedral, the fort on the hill, the fort with the palace in it and the fort on the shore
var landmarks = []landmark{
	{"way/110317488", "se", -20},
	{"way/146247418", "pico", 32},
	{"way/137755873", "lourenco", -4},
	{"way/1571749618", "tiago", 16},
}

// landmarkTag is what the rectangles under a landmark are tagged: ground laid as a building's,
// by which nothing stands
const landmarkTag = "landmark"

// landmarksFile is OpenStreetMap's answer with the landmarks' outlines
var landmarksFile string

// withLandmarks is bs with the landmarks the map draws as no building of its own, each by its
// outline in file where in holds the whole of it
func withLandmarks(bs []building, file string, fr frame, in func(pt) bool) ([]building, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var ans osmAnswer
	if err := json.Unmarshal(data, &ans); err != nil {
		return nil, err
	}
	for _, e := range ans.Elements {
		id := fmt.Sprintf("building/%s/%d", e.Type, e.ID)
		if landmarkOf(id) == nil ||
			slices.ContainsFunc(bs, func(b building) bool { return b.id == id }) {
			continue
		}
		var s shape
		for _, g := range e.Geometry {
			s.outer = append(s.outer, fr.at(g.Lon, g.Lat))
		}
		if n := len(s.outer); n > 1 && s.outer[0] == s.outer[n-1] {
			s.outer = s.outer[:n-1]
		}
		if len(s.outer) < 3 {
			return nil, fmt.Errorf("%s: the landmark %s has no outline", file, id)
		}
		if slices.ContainsFunc(s.outer, func(p pt) bool { return !in(p) }) {
			continue
		}
		m := s.moments()
		wings, miss := s.laid(m)
		bs = append(bs, building{id: id, tags: map[string]string{"building": "yes"}, shape: s,
			area: m.a, wings: wings, miss: miss})
	}
	return bs, nil
}

// landmarkGround is the outline the ground under a landmark's model is laid on whole, one
// floor under it, cut back off the ways; false where too little of it is left
func landmarkGround(b building, ways *wayIndex) ([]pt, bool) {
	ring := tidied(b.shape.outer)
	if len(ring) < 3 || !simple(ring) {
		return nil, false
	}
	all := ringArea(ring)
	ring, ok := ways.off(ring)
	if !ok || !simple(ring) || ringArea(ring) < outlineKept*all {
		return nil, false
	}
	return ring, true
}

// landmarkOf is the landmark the building of that id stands as, nil where it is none
func landmarkOf(id string) *landmark {
	for i, l := range landmarks {
		if strings.TrimPrefix(id, "building/") == l.element {
			return &landmarks[i]
		}
	}
	return nil
}

// box is the rectangle a landmark's model stands on: the box of the outline along the way its
// walls run nearest the landmark's, the model's origin its middle
func (l *landmark) box(s shape) rect {
	phi := wallsOf(s.outer)
	want := l.toward * math.Pi / 180
	for k := range 4 {
		if a := phi + float64(k)*math.Pi/2; math.Abs(math.Remainder(a-want, 2*math.Pi)) <=
			math.Pi/4 {
			phi = a
			break
		}
	}
	u := pt{math.Cos(phi), math.Sin(phi)}
	v := pt{-u.y, u.x}
	lo, hi := pt{math.Inf(1), math.Inf(1)}, pt{math.Inf(-1), math.Inf(-1)}
	for _, p := range s.outer {
		a, b := p.dot(u), p.dot(v)
		lo, hi = pt{min(lo.x, a), min(lo.y, b)}, pt{max(hi.x, a), max(hi.y, b)}
	}
	mid := u.mul((lo.x + hi.x) / 2).add(v.mul((lo.y + hi.y) / 2))
	return rect{mid: mid, u: u, v: v, hu: (hi.x - lo.x) / 2, hv: (hi.y - lo.y) / 2}
}

// holds is whether p lies within ring
func holds(ring []pt, p pt) bool {
	in := false
	for i, a := range ring {
		b := ring[(i+1)%len(ring)]
		if (a.y > p.y) != (b.y > p.y) && p.x < a.x+(b.x-a.x)*(p.y-a.y)/(b.y-a.y) {
			in = !in
		}
	}
	return in
}
