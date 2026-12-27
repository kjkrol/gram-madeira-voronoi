package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kjkrol/aabbworld/geom"
	"github.com/kjkrol/gram/plugins/board/mapfile"
)

// waysFile is OpenStreetMap's answer of the window's ways, its footpaths read from it; empty,
// the level has the island's map's alone.
var waysFile string

// wayNumber is the number of the way a feature of the island's map named id was cut of
func wayNumber(id string) (int64, bool) {
	rest, ok := strings.CutPrefix(id, "way/")
	if !ok {
		return 0, false
	}
	if k := strings.IndexAny(rest, ":/"); k >= 0 {
		rest = rest[:k]
	}
	n, err := strconv.ParseInt(rest, 10, 64)
	return n, err == nil
}

// footpath tells a way of the map walked alone that the island's map leaves out: a footway or
// a path that is no pavement by a street and no crossing, on the ground under the sky
func footpath(t map[string]string) bool {
	set := func(k string) bool { return t[k] != "" && t[k] != "no" }
	switch t["highway"] {
	case "footway", "path":
	default:
		return false
	}
	switch t["footway"] {
	case "sidewalk", "crossing", "traffic_island":
		return false
	}
	layer := t["layer"] != "" && t["layer"] != "0"
	return !set("bridge") && !set("tunnel") && !set("covered") && !set("indoor") && !layer &&
		t["area"] != "yes" && t["access"] != "no"
}

// footpathsOf are the footpaths of the answer in file within the window which have (the ways
// the island's map gives) lacks, each a pavement's line of the level
func footpathsOf(file string, fr frame, win window, have []mapfile.Feature,
	place func(geom.Vec) [2]float64) ([]feature, float64, error) {
	if file == "" {
		return nil, 0, nil
	}
	ans, err := answerOf(file)
	if err != nil {
		return nil, 0, err
	}
	known := map[int64]bool{}
	for _, f := range have {
		if n, ok := wayNumber(f.ID); ok {
			known[n] = true
		}
	}
	var out []feature
	var long float64
	for _, e := range ans.Elements {
		if e.Type != "way" || known[e.ID] || !footpath(e.Tags) || len(e.Geometry) < 2 {
			continue
		}
		path := make([]geom.Vec, len(e.Geometry))
		for i, g := range e.Geometry {
			path[i] = fr.at(g.Lon, g.Lat).vec()
		}
		tags := map[string]string{"highway": "footway", "footway": "sidewalk"}
		for _, k := range []string{"name", "width"} {
			if v := e.Tags[k]; v != "" {
				tags[k] = v
			}
		}
		for k, run := range clipped(path, win) {
			line := make([][2]float64, len(run))
			for i, p := range run {
				line[i] = place(p)
				if i > 0 {
					long += ptOf(run[i-1]).dist(ptOf(p))
				}
			}
			id := fmt.Sprintf("way/%d", e.ID)
			if k > 0 {
				id = fmt.Sprintf("%s/%d", id, k+1)
			}
			out = append(out, feature{"Feature", id, tags, geometry{"LineString", line}})
		}
	}
	return out, long, nil
}
