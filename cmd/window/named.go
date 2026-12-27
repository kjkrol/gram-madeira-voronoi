package main

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
)

// how near a building's outline an address of the map lies to be the building's, metres
const addressNear = 3.0

// wayNames are the names OpenStreetMap gives its ways, by their ids; addressesFile its answer
// of the window's addresses. Empty, the level tells neither.
var (
	wayNames      map[int64]string
	addressesFile string
)

// address is a house's number and its street's name where the map tells them, the island's
// metres
type address struct {
	at             pt
	number, street string
}

// namesOf are the names of the ways in OpenStreetMap's answer file, none of an empty file's
func namesOf(file string) (map[int64]string, error) {
	if file == "" {
		return nil, nil
	}
	ans, err := answerOf(file)
	if err != nil {
		return nil, err
	}
	out := map[int64]string{}
	for _, e := range ans.Elements {
		if name := e.Tags["name"]; e.Type == "way" && name != "" {
			out[e.ID] = name
		}
	}
	return out, nil
}

// nameOf is the name of the way a feature of the island's map named id was cut of
func nameOf(id string) string {
	rest, ok := strings.CutPrefix(id, "way/")
	if !ok {
		return ""
	}
	if k := strings.IndexAny(rest, ":/"); k >= 0 {
		rest = rest[:k]
	}
	n, err := strconv.ParseInt(rest, 10, 64)
	if err != nil {
		return ""
	}
	return wayNames[n]
}

func answerOf(file string) (*osmAnswer, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var ans osmAnswer
	if err := json.Unmarshal(data, &ans); err != nil {
		return nil, err
	}
	return &ans, nil
}

// addressIndex are the map's addresses by the squares of side they lie in
type addressIndex struct {
	side float64
	by   map[[2]int][]address
}

// addressesOf are the addresses in OpenStreetMap's answer file, none of an empty file's
func addressesOf(file string, fr frame) (*addressIndex, error) {
	idx := &addressIndex{side: 32, by: map[[2]int][]address{}}
	if file == "" {
		return idx, nil
	}
	ans, err := answerOf(file)
	if err != nil {
		return nil, err
	}
	for _, e := range ans.Elements {
		if number := e.Tags["addr:housenumber"]; e.Type == "node" && number != "" {
			a := address{at: fr.at(e.Lon, e.Lat), number: number, street: e.Tags["addr:street"]}
			k := idx.square(a.at)
			idx.by[k] = append(idx.by[k], a)
		}
	}
	return idx, nil
}

func (x *addressIndex) square(p pt) [2]int {
	return [2]int{int(p.x / x.side), int(p.y / x.side)}
}

// of are the addresses within the outline s or addressNear of it
func (x *addressIndex) of(s shape) []address {
	lo, hi := s.outer[0], s.outer[0]
	for _, p := range s.outer[1:] {
		lo, hi = pt{min(lo.x, p.x), min(lo.y, p.y)}, pt{max(hi.x, p.x), max(hi.y, p.y)}
	}
	a := x.square(pt{lo.x - addressNear, lo.y - addressNear})
	b := x.square(pt{hi.x + addressNear, hi.y + addressNear})
	var out []address
	for i := a[0]; i <= b[0]; i++ {
		for j := a[1]; j <= b[1]; j++ {
			for _, ad := range x.by[[2]int{i, j}] {
				if ringHolds(s.outer, ad.at) || ringDist(s.outer, ad.at) <= addressNear {
					out = append(out, ad)
				}
			}
		}
	}
	return out
}

func ringHolds(r []pt, p pt) bool {
	in := false
	for i := range r {
		a, b := r[i], r[(i+1)%len(r)]
		if (a.y > p.y) != (b.y > p.y) && p.x < a.x+(p.y-a.y)*(b.x-a.x)/(b.y-a.y) {
			in = !in
		}
	}
	return in
}

func ringDist(r []pt, p pt) float64 {
	d := segDist(p, r[len(r)-1], r[0])
	for i := 1; i < len(r); i++ {
		d = min(d, segDist(p, r[i-1], r[i]))
	}
	return d
}

// addressed gives each address of a building to the rectangle of rs nearest it, a rectangle
// keeping the nearest of those it is given: the address of each, the zero one where it has none
func addressed(rs []rect, of []address) []address {
	out := make([]address, len(rs))
	near := make([]float64, len(rs))
	for _, a := range of {
		best, d := -1, 0.0
		for i, r := range rs {
			if e := ringDist(cornersOf(r), a.at); best < 0 || e < d {
				best, d = i, e
			}
		}
		if best >= 0 && (out[best].number == "" || d < near[best]) {
			out[best], near[best] = a, d
		}
	}
	return out
}

func cornersOf(r rect) []pt {
	c := r.corners()
	return c[:]
}
