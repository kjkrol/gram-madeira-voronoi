// Command window cuts a window out of the island's level in tiles (madeira/geography, as gramap
// wrote it) into a level in files whose roads are laid as bands: the heights and the sea's depths
// under it, and the roads, the ways to walk, the squares, the car parks and the streams lying in
// it, a line cut at its edges and an area kept where it lies within them whole.
//
//	go run ./cmd/window -centre 39168,30336 -size 2048,2560 -to madeira/level
//
// A place is metres east of the island's west edge and south of its north edge, as the world
// has them; the window's corner and size are kept to the heights' pixel.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/kjkrol/aabbworld/geom"
	"github.com/kjkrol/gram/plugins/board/mapfile"
	"github.com/kjkrol/gram/plugins/mosaic"
	"github.com/kjkrol/gram/plugins/roads/site"
	"go.yaml.in/yaml/v3"
)

func main() {
	from := flag.String("from", "madeira/geography", "the island's level in tiles")
	to := flag.String("to", "madeira/level", "where the window's level is written")
	centre := flag.String("centre", "39168,30336", "the window's middle, metres: x,y")
	size := flag.String("size", "2048,2560", "the window's size, metres: width,height")
	recipe := flag.String("recipe", "madeira.yaml", "the island's recipe, its frame's middle")
	modelDir := flag.String("models", "madeira/models", "the game's models a house may stand as")
	houses := flag.String("buildings", "sources/osm/funchal-buildings.json",
		"OpenStreetMap's answer of the window's buildings and entrances")
	walks := flag.String("walks", "mapped", "the streets' pavements: mapped, the map's own "+
		"lines beside a street kept; table, those left out and a pavement by each kerb with room")
	audit := flag.Bool("audit", false, "every building left on a way listed, the largest first")
	ways := flag.String("ways", "sources/osm/funchal-ways.json",
		"OpenStreetMap's answer of the window's ways, their names read; empty, none named")
	addresses := flag.String("addresses", "sources/osm/funchal-addresses.json",
		"OpenStreetMap's answer of the window's addresses; empty, no building numbered")
	stood := flag.String("landmarks", "sources/osm/funchal-landmarks.json",
		"OpenStreetMap's answer of the outlines of what stands as a model of its own")
	flag.Parse()
	tableWalks, auditList, addressesFile, waysFile = *walks == "table", *audit, *addresses, *ways
	landmarksFile = *stood
	var err error
	if wayNames, err = namesOf(*ways); err != nil {
		log.Fatal(err)
	}
	mid, err := pair(*centre)
	if err != nil {
		log.Fatal(err)
	}
	wide, err := pair(*size)
	if err != nil {
		log.Fatal(err)
	}
	models, err := houseModels(*modelDir)
	if err != nil {
		log.Fatal(err)
	}
	if err := cut(*from, *to, *recipe, *houses, models, mid, wide); err != nil {
		log.Fatal(err)
	}
}

func pair(s string) ([2]float64, error) {
	var out [2]float64
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return out, fmt.Errorf("%q is no pair x,y", s)
	}
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return out, err
		}
		out[i] = v
	}
	return out, nil
}

// recipe is what of the island's recipe the window reads: the middle of its frame, and how a
// road of each highway lies across with the radius a junction's kerbs round at
type recipe struct {
	Area struct {
		Centre [2]float64 `yaml:"centre"`
	} `yaml:"area"`
	Board struct {
		Corner float32                    `yaml:"corner"`
		Roads  map[string]mapfile.Section `yaml:"roads"`
	} `yaml:"board"`
}

// island is what of the island's manifest the window's own takes over
type island struct {
	Heights struct {
		Pixel  float32 `yaml:"pixel"`
		Lowest float32 `yaml:"lowest"`
		Step   float32 `yaml:"step"`
	} `yaml:"heights"`
}

// window is the box cut, the world's metres
type window struct {
	x0, y0, w, h float32
}

func cut(from, to, recipeFile, housesFile string, models []houseModel, mid, size [2]float64) error {
	l, err := mapfile.Load(os.DirFS(from), "level.yaml")
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(recipeFile)
	if err != nil {
		return err
	}
	var rc recipe
	if err := yaml.Unmarshal(raw, &rc); err != nil {
		return err
	}
	fr := frame{lon: rc.Area.Centre[0], lat: rc.Area.Centre[1], w: float64(l.Width),
		h: float64(l.Height)}
	// the recipe's road table, as it stands now, over the one the island's map was made by
	sections, corner := l.Sections, l.Corner
	if len(rc.Board.Roads) > 0 {
		sections, corner = rc.Board.Roads, rc.Board.Corner
	}
	data, err := os.ReadFile(filepath.Join(from, "level.yaml"))
	if err != nil {
		return err
	}
	var own island
	if err := yaml.Unmarshal(data, &own); err != nil {
		return err
	}
	px := float64(own.Heights.Pixel)
	if px <= 0 {
		return fmt.Errorf("%s tells no heights' pixel", from)
	}
	w := math.Round(size[0]/px) * px
	h := math.Round(size[1]/px) * px
	x0 := math.Round((mid[0]-w/2)/px) * px
	y0 := math.Round((mid[1]-h/2)/px) * px
	if x0 < 0 || y0 < 0 || x0+w > float64(l.Width) || y0+h > float64(l.Height) || w <= 0 ||
		h <= 0 {
		return fmt.Errorf("the window %gx%g at %g,%g leaves the island's %gx%g", w, h, x0, y0,
			l.Width, l.Height)
	}
	win := window{float32(x0), float32(y0), float32(w), float32(h)}
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	if err := writeHeights(l, own, win, filepath.Join(to, "heights.png")); err != nil {
		return err
	}
	seaPixel := float32(0)
	if l.Sea != nil {
		seaPixel = l.Sea.Pixel
		if err := writeSea(l.Sea, win, filepath.Join(to, "sea.png")); err != nil {
			return err
		}
	}
	more := func(all []mapfile.Feature, place func(geom.Vec) [2]float64) (*houses, error) {
		return buildingsOf(housesFile, fr, all, sections, models, win, place)
	}
	paths := func(all []mapfile.Feature, place func(geom.Vec) [2]float64) ([]feature, error) {
		out, long, err := footpathsOf(waysFile, fr, win, all, place)
		log.Printf("footpaths the island's map lacks: %d lines, %.1f km", len(out), long/1000)
		return out, err
	}
	// the network of the window's roads as the game's level reads them: the level so far, its
	// heights with it, read as the game reads it
	network := func(out []feature, sections map[string]mapfile.Section) (*site.Network, error) {
		dir, err := os.MkdirTemp("", "window")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(dir)
		for _, file := range []string{"heights.png", "sea.png"} {
			data, err := os.ReadFile(filepath.Join(to, file))
			if err != nil {
				continue
			}
			if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
				return nil, err
			}
		}
		if err := writeCollection(out, filepath.Join(dir, "features.geojson")); err != nil {
			return nil, err
		}
		err = writeManifest(l, own, win, seaPixel, sections, corner,
			filepath.Join(dir, "level.yaml"))
		if err != nil {
			return nil, err
		}
		m, err := mosaic.Load(os.DirFS(dir), "level.yaml")
		if err != nil {
			return nil, err
		}
		return m.Roads, nil
	}
	n, sections, err := writeFeatures(l, win, filepath.Join(to, "features.geojson"), sections,
		network, more, paths)
	if err != nil {
		return err
	}
	err = writeManifest(l, own, win, seaPixel, sections, corner, filepath.Join(to, "level.yaml"))
	if err != nil {
		return err
	}
	log.Printf("a window of %gx%g m at %g,%g, %d features, into %s", w, h, x0, y0, n, to)
	return nil
}

// heightStep is the step the window's heights are kept by, metres: the level's ground is
// baked in steps as high, and a town's kerbs and squares want finer ones than the island's
const heightStep = 0.01

// writeHeights writes the window's heights, a pixel a corner as the island's, in steps of
// heightStep
func writeHeights(l *mapfile.File, own island, win window, name string) error {
	px := own.Heights.Pixel
	cols, rows := int(win.w/px)+1, int(win.h/px)+1
	img := image.NewGray16(image.Rect(0, 0, cols, rows))
	for j := range rows {
		for i := range cols {
			at := l.HeightAt(win.x0+float32(i)*px, win.y0+float32(j)*px)
			v := math.Round(float64(at-own.Heights.Lowest) / heightStep)
			if v > math.MaxUint16 {
				return fmt.Errorf("the window's ground stands %g m over its lowest, more than "+
					"steps of %g m keep", at-own.Heights.Lowest, heightStep)
			}
			img.SetGray16(i, j, color.Gray16{Y: uint16(max(v, 0))})
		}
	}
	return writePNG(name, img)
}

// writeSea writes how deep the sea lies under the window, at the island's own pixel and step
func writeSea(s *mapfile.Sea, win window, name string) error {
	cols := int(math.Ceil(float64(win.w/s.Pixel))) + 1
	rows := int(math.Ceil(float64(win.h/s.Pixel))) + 1
	img := image.NewGray(image.Rect(0, 0, cols, rows))
	for j := range rows {
		for i := range cols {
			at := s.At(win.x0+float32(i)*s.Pixel, win.y0+float32(j)*s.Pixel)
			v := math.Round(float64(at / s.Step))
			img.SetGray(i, j, color.Gray{Y: uint8(min(max(v, 0), math.MaxUint8))})
		}
	}
	return writePNG(name, img)
}

func writePNG(name string, img image.Image) error {
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

type geometry struct {
	Type        string `json:"type"`
	Coordinates any    `json:"coordinates"`
}

type feature struct {
	Type       string            `json:"type"`
	ID         string            `json:"id"`
	Properties map[string]string `json:"properties"`
	Geometry   geometry          `json:"geometry"`
}

// auditList lists every building the window leaves on a way as it is cut
var auditList bool

// writeFeatures writes what of the island's features the window holds, as GeoJSON in metres
// east and north of the window's south-west corner. Left out: the land cover's areas, which a
// level of the mosaic's lays by its cells; and the pieces of an area cut to a tile, but a
// coastline's, which are cut to the window. The streets are fitted to the room the map's
// outlines of their buildings leave them (fitStreets), the sections that takes given back with
// the table's; the buildings' rectangles are laid off the streets as fitted after. paths are
// the footpaths the island's map lacks.
func writeFeatures(l *mapfile.File, win window, name string,
	sections map[string]mapfile.Section,
	network func([]feature, map[string]mapfile.Section) (*site.Network, error),
	more func([]mapfile.Feature, func(geom.Vec) [2]float64) (*houses, error),
	paths func([]mapfile.Feature, func(geom.Vec) [2]float64) ([]feature, error),
) (int, map[string]mapfile.Section, error) {
	box := geom.NewAABB(geom.NewVec(win.x0, win.y0), geom.NewVec(win.x0+win.w, win.y0+win.h))
	all, err := l.Within(box, 0)
	if err != nil {
		return 0, nil, err
	}
	place := func(p geom.Vec) [2]float64 {
		return [2]float64{round(p.X - win.x0), round(win.y0 + win.h - p.Y)}
	}
	var out []feature
	for _, f := range all {
		if k := f.Kind(); k == mapfile.Other || k == mapfile.Coast || f.Tags["clipped"] == "true" ||
			tableWalks && k == mapfile.Pavement {
			continue
		}
		tags := maps.Clone(f.Tags)
		if name := nameOf(f.ID); name != "" && tags["highway"] != "" {
			tags["name"] = name
		}
		switch f.Shape {
		case mapfile.Point:
			if inside(f.Path[0], win) {
				out = append(out, feature{"Feature", f.ID, tags,
					geometry{"Point", place(f.Path[0])}})
			}
		case mapfile.Line:
			for k, run := range clipped(f.Path, win) {
				line := make([][2]float64, len(run))
				for i, p := range run {
					line[i] = place(p)
				}
				id := f.ID
				if k > 0 {
					id = fmt.Sprintf("%s/%d", f.ID, k+1)
				}
				out = append(out, feature{"Feature", id, tags, geometry{"LineString", line}})
			}
		case mapfile.Area:
			rings := append([][]geom.Vec{f.Path}, f.Holes...)
			if !slices.ContainsFunc(rings[0], func(p geom.Vec) bool { return !inside(p, win) }) {
				var coords [][][2]float64
				for _, ring := range rings {
					closed := make([][2]float64, 0, len(ring)+1)
					for _, p := range ring {
						closed = append(closed, place(p))
					}
					if len(ring) > 0 && ring[0] != ring[len(ring)-1] {
						closed = append(closed, place(ring[0]))
					}
					coords = append(coords, closed)
				}
				out = append(out, feature{"Feature", f.ID, tags, geometry{"Polygon", coords}})
			}
		}
	}
	walked, err := paths(all, place)
	if err != nil {
		return 0, nil, err
	}
	out = append(out, walked...)
	hs, err := more(all, place)
	if err != nil {
		return 0, nil, err
	}
	shores, err := coasts(l, win, place)
	if err != nil {
		return 0, nil, err
	}
	out = append(out, shores...)
	// the streets fitted to the map's walls first: fitted to the rectangles, one on a street
	// would narrow it; the rectangles laid off the table's streets first, a street would be
	// laid as wide as the table where its walls stand nearer
	as := func(p pt) pt { return p }
	out, sections = fitStreets(out, hs.walls(laidWays(out, sections, as)), sections)
	world := func(p pt) pt { return pt{p.x + float64(win.x0), float64(win.y0+win.h) - p.y} }
	// the rectangles laid off the ways as the level draws them: a bridge's deck among them,
	// and a tunnel's stretch the ground does not cover, laid open
	n, err := network(out, sections)
	if err != nil {
		return 0, nil, err
	}
	out = append(out, hs.lay(drawnWays(n, win, world))...)
	auditBuildings(out, hs.outlines(), drawnWays(n, win, as), float64(win.h), auditList)
	slices.SortStableFunc(out, func(a, b feature) int { return strings.Compare(a.ID, b.ID) })
	return len(out), sections, writeCollection(out, name)
}

// writeCollection writes features as a GeoJSON collection, a feature a line
func writeCollection(out []feature, name string) error {
	var b strings.Builder
	b.WriteString("{\"type\": \"FeatureCollection\", \"features\": [\n")
	for i, f := range out {
		line, err := json.Marshal(f)
		if err != nil {
			return err
		}
		b.Write(line)
		if i < len(out)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("]}\n")
	return os.WriteFile(name, []byte(b.String()), 0o644)
}

// coasts is the island's coastlines within the window, each outline cut to it: the land
// reaching the window's edge ends along it
func coasts(l *mapfile.File, win window, place func(geom.Vec) [2]float64) ([]feature, error) {
	// the tier a level's coasts are read from as its ground is laid
	tier := 0
	if l.Tier(mapfile.Overview) {
		tier = mapfile.Overview
	}
	box := geom.NewAABB(geom.NewVec(win.x0, win.y0), geom.NewVec(win.x0+win.w, win.y0+win.h))
	all, err := l.Within(box, tier)
	if err != nil {
		return nil, err
	}
	var out []feature
	for _, f := range all {
		if f.Kind() != mapfile.Coast {
			continue
		}
		var coords [][][2]float64
		for _, ring := range append([][]geom.Vec{f.Path}, f.Holes...) {
			cut := within(ring, win)
			if len(cut) < 3 {
				// a hole of an outline wholly outside is outside too
				if len(coords) == 0 {
					break
				}
				continue
			}
			closed := make([][2]float64, 0, len(cut)+1)
			for _, p := range cut {
				closed = append(closed, place(p))
			}
			coords = append(coords, append(closed, closed[0]))
		}
		if len(coords) > 0 {
			out = append(out, feature{"Feature", fmt.Sprintf("coast/%d", len(out)+1),
				map[string]string{"natural": "coastline"}, geometry{"Polygon", coords}})
		}
	}
	return out, nil
}

// within is what of an outline lies within the window (Sutherland–Hodgman): where the window
// cuts it in two, the pieces are joined along the window's edge by a stretch there and back
func within(ring []geom.Vec, win window) []geom.Vec {
	if n := len(ring); n > 1 && ring[0] == ring[n-1] {
		ring = ring[:n-1]
	}
	for _, e := range [4]struct {
		in func(geom.Vec) bool
		at func(a, b geom.Vec) geom.Vec
	}{
		{func(p geom.Vec) bool { return p.X >= win.x0 }, crossX(win.x0)},
		{func(p geom.Vec) bool { return p.X <= win.x0+win.w }, crossX(win.x0 + win.w)},
		{func(p geom.Vec) bool { return p.Y >= win.y0 }, crossY(win.y0)},
		{func(p geom.Vec) bool { return p.Y <= win.y0+win.h }, crossY(win.y0 + win.h)},
	} {
		var out []geom.Vec
		for i, p := range ring {
			q := ring[(i+1)%len(ring)]
			switch {
			case e.in(p) && e.in(q):
				out = append(out, q)
			case e.in(p):
				out = append(out, e.at(p, q))
			case e.in(q):
				out = append(out, e.at(p, q), q)
			}
		}
		ring = out
	}
	return ring
}

// crossX is where a stretch crosses the line of the easting x
func crossX(x float32) func(a, b geom.Vec) geom.Vec {
	return func(a, b geom.Vec) geom.Vec {
		return geom.NewVec(x, a.Y+(b.Y-a.Y)*(x-a.X)/(b.X-a.X))
	}
}

// crossY is where a stretch crosses the line of the southing y
func crossY(y float32) func(a, b geom.Vec) geom.Vec {
	return func(a, b geom.Vec) geom.Vec {
		return geom.NewVec(a.X+(b.X-a.X)*(y-a.Y)/(b.Y-a.Y), y)
	}
}

// round keeps a place to the millimetre
func round(v float32) float64 { return math.Round(float64(v)*1000) / 1000 }

func inside(p geom.Vec, win window) bool {
	return p.X >= win.x0 && p.X <= win.x0+win.w && p.Y >= win.y0 && p.Y <= win.y0+win.h
}

// clipped is what of a line lies within the window, a run each stretch of it within, the places
// where it crosses an edge put in
func clipped(path []geom.Vec, win window) [][]geom.Vec {
	var runs [][]geom.Vec
	var cur []geom.Vec
	flush := func() {
		if len(cur) > 1 {
			runs = append(runs, cur)
		}
		cur = nil
	}
	for k := 1; k < len(path); k++ {
		a, b := path[k-1], path[k]
		t0, t1, ok := clip(a, b, win)
		if !ok {
			flush()
			continue
		}
		d := b.Sub(a)
		from := geom.NewVec(a.X+d.X*t0, a.Y+d.Y*t0)
		upto := geom.NewVec(a.X+d.X*t1, a.Y+d.Y*t1)
		if len(cur) == 0 || cur[len(cur)-1] != from {
			flush()
			cur = append(cur, from)
		}
		cur = append(cur, upto)
		if t1 < 1 {
			flush()
		}
	}
	flush()
	return runs
}

// clip is the stretch of the segment from a to b within the window (Liang–Barsky), as shares of
// its length; false where none lies within
func clip(a, b geom.Vec, win window) (t0, t1 float32, ok bool) {
	t0, t1 = 0, 1
	dx, dy := b.X-a.X, b.Y-a.Y
	for _, e := range [4][2]float32{
		{-dx, a.X - win.x0},
		{dx, win.x0 + win.w - a.X},
		{-dy, a.Y - win.y0},
		{dy, win.y0 + win.h - a.Y},
	} {
		p, q := e[0], e[1]
		if p == 0 {
			if q < 0 {
				return 0, 0, false
			}
			continue
		}
		r := q / p
		if p < 0 {
			t0 = max(t0, r)
		} else {
			t1 = min(t1, r)
		}
	}
	return t0, t1, t0 < t1
}

// header is what the window's manifest says of where it lies and what it is made of
const header = `# A window of the island, %s by %s m, its north-west corner %s m east and
# %s m south of the island's, cut by cmd/window from the level gramap wrote. Heights: the
# Terrain Tiles on AWS (Mapzen's Tilezen terrarium). Roads, ways to walk, squares and car
# parks: © OpenStreetMap contributors, under the ODbL; see
# https://www.openstreetmap.org/copyright
`

// writeManifest writes the window's manifest: the island's road table and corners, its roads
// laid as bands
func writeManifest(l *mapfile.File, own island, win window, seaPixel float32,
	sections map[string]mapfile.Section, corner float32, name string) error {
	short := func(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) }
	var b strings.Builder
	fmt.Fprintf(&b, header, short(win.w), short(win.h), short(win.x0), short(win.y0))
	fmt.Fprintf(&b, "size: [%s, %s]\n", short(win.w), short(win.h))
	fmt.Fprintf(&b, "seed: %d\n", l.Seed)
	fmt.Fprintf(&b, "heights: {file: heights.png, pixel: %s, lowest: %s, step: %s}\n",
		short(own.Heights.Pixel), short(own.Heights.Lowest), short(heightStep))
	b.WriteString("features: features.geojson\n")
	if l.Sea != nil {
		fmt.Fprintf(&b, "sea: {file: sea.png, pixel: %s, step: %s}\n", short(seaPixel),
			short(l.Sea.Step))
	}
	if corner > 0 {
		fmt.Fprintf(&b, "corner: %s\n", short(corner))
	}
	b.WriteString("roads:\n")
	for _, class := range slices.Sorted(maps.Keys(sections)) {
		s := sections[class]
		var parts []string
		for _, f := range []struct {
			key string
			v   float32
		}{{"lanes", float32(s.Lanes)}, {"lane", s.Lane}, {"walk", s.Walk}, {"kerb", s.Kerb},
			{"verge", s.Verge}, {"green", s.Green}} {
			if f.v != 0 {
				parts = append(parts, f.key+": "+short(f.v))
			}
		}
		if s.Sidewalk != "" {
			parts = append(parts, "sidewalk: "+strconv.Quote(s.Sidewalk))
		}
		fmt.Fprintf(&b, "  %s: {%s}\n", class, strings.Join(parts, ", "))
	}
	var whole struct {
		Coast struct {
			Least *float32 `yaml:"least"`
		} `yaml:"coast"`
	}
	if _, err := l.Part("mosaic", &whole); err != nil {
		return err
	}
	if whole.Coast.Least != nil {
		fmt.Fprintf(&b, "mosaic: {roads: bands, coast: {least: %s}}\n",
			short(*whole.Coast.Least))
	} else {
		b.WriteString("mosaic: {roads: bands}\n")
	}
	return os.WriteFile(name, []byte(b.String()), 0o644)
}
