package main

import (
	"math"
	"testing"

	"github.com/kjkrol/aabbworld/geom"
	"github.com/kjkrol/gram/plugins/board/mapfile"
)

var testSections = map[string]mapfile.Section{
	"residential": {Lanes: 2, Lane: 3, Walk: 2, Kerb: 0.12, Verge: 1.5},
}

func same(p pt) pt { return p }

// a residential street along the x axis with no pavement: its carriageway 3 m either side
func testStreet() feature {
	return feature{"Feature", "street", map[string]string{"highway": "residential",
		"sidewalk": "no"}, geometry{"LineString", [][2]float64{{-60, 0}, {60, 0}}}}
}

func box(x0, y0, x1, y1 float64) shape {
	return shape{outer: []pt{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}}
}

func rectOf(x0, y0, x1, y1 float64) rect {
	return rect{mid: pt{(x0 + x1) / 2, (y0 + y1) / 2}, u: pt{1, 0}, v: pt{0, 1},
		hu: (x1 - x0) / 2, hv: (y1 - y0) / 2}
}

func testHouses(bs ...building) *houses {
	for i := range bs {
		bs[i].area = bs[i].shape.moments().a
		bs[i].wings, bs[i].miss = bs[i].shape.wings(splitDepth)
	}
	return &houses{bs: bs, ways: &band{segs: map[[2]int][]bandSeg{}},
		place: func(v geom.Vec) [2]float64 { return [2]float64{float64(v.X), float64(v.Y)} },
		t:     tally{byTag: map[string]int{}, models: map[string]int{}, storeys: map[int]int{}}}
}

func onAnyWay(t *testing.T, ways *wayIndex, r rect) {
	t.Helper()
	cs := r.corners()
	if _, on := ways.onto(cs[:]); on {
		t.Errorf("%+v lies on a way", r)
	}
}

func TestRectangleOffTheStreetCutBackToItsEdge(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	// the outline keeps off the carriageway, the rectangle reaches 2 m onto it
	pieces, cuts := offWays(rectOf(-5, 1, 5, 14), box(-5, 4, 5, 14), ways)
	if cuts != 1 || len(pieces) != 1 {
		t.Fatalf("%d pieces in %d cuts, want one in one", len(pieces), cuts)
	}
	p := pieces[0]
	if lo := p.mid.y - p.hv; math.Abs(lo-3) > 1e-6 || math.Abs(p.mid.y+p.hv-14) > 1e-6 {
		t.Errorf("the piece spans %g..%g across, want 3..14", lo, p.mid.y+p.hv)
	}
	if math.Abs(2*p.hu-10) > 1e-6 {
		t.Errorf("the piece is %g m long, want the rectangle's 10", 2*p.hu)
	}
	onAnyWay(t, ways, p)
}

func TestPassageOverTheStreetStandsEitherSideOfIt(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	s := box(-5, -12, 5, 12)
	pieces, _ := offWays(rectOf(-5, -12, 5, 12), s, ways)
	if len(pieces) != 2 {
		t.Fatalf("%d pieces, want one either side", len(pieces))
	}
	for _, p := range pieces {
		if math.Abs(p.area()-90) > 1e-6 {
			t.Errorf("a piece of %g m², want 90", p.area())
		}
		onAnyWay(t, ways, p)
	}
	h := testHouses(building{id: "building/way/1", tags: map[string]string{"building": "yes"},
		shape: s})
	if w := h.walls(ways); len(w) != 0 || h.t.passages != 1 {
		t.Errorf("%d walls and %d passages, want the passage alone", len(w), h.t.passages)
	}
}

func TestBuildingWithTooLittleOffTheStreetStandsNot(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	// 2 m by 5 m left off the carriageway: under leastArea
	h := testHouses(building{id: "building/way/1", tags: map[string]string{"building": "yes"},
		shape: box(-2.5, 1, 2.5, 5)})
	if out := h.lay(ways); len(out) != 0 || h.t.gone != 1 {
		t.Errorf("%d features and %d gone, want none standing", len(out), h.t.gone)
	}
}

func TestDoorOfTheMapStaysOnAWallStanding(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	h := testHouses(building{id: "building/way/1", tags: map[string]string{"building": "yes"},
		shape: box(-5, 1, 5, 12)})
	h.entrances = []pt{{0, 1}}
	out := h.lay(ways)
	var walls [][2]float64
	var door pt
	doors := 0
	for _, f := range out {
		switch c := f.Geometry.Coordinates.(type) {
		case [][][2]float64:
			walls = c[0]
		case [2]float64:
			door, doors = pt{c[0], c[1]}, doors+1
		}
	}
	if len(walls) == 0 || doors != 1 {
		t.Fatalf("%d walls and %d doors, want a building with its door", len(walls), doors)
	}
	near := math.Inf(1)
	for i := 1; i < len(walls); i++ {
		a, b := pt{walls[i-1][0], walls[i-1][1]}, pt{walls[i][0], walls[i][1]}
		near = min(near, segDist(door, a, b))
	}
	if near > 1e-3 || door.y < 3-1e-3 {
		t.Errorf("the door at %v lies %g m off the walls standing, want on them", door, near)
	}
}

func TestStreetFittedToTheWallsBeforeTheRectanglesAreCut(t *testing.T) {
	// walls 4 m either side leave the carriageway its 6 m; a rectangle reaching 2 m onto it
	// narrows it not, and is cut back to its edge
	h := testHouses(
		building{id: "building/way/1", tags: map[string]string{"building": "yes"},
			shape: box(-20, 4, 20, 12)},
		building{id: "building/way/2", tags: map[string]string{"building": "yes"},
			shape: box(-20, -12, 20, -4)})
	h.bs[0].wings = []rect{rectOf(-20, 1, 20, 12)}
	street := []feature{testStreet()}
	fitted, sections := fitStreets(street, h.walls(laidWays(street, testSections, same)),
		testSections)
	for _, f := range fitted {
		if f.Properties["width"] != "" {
			t.Errorf("%s narrowed to %s m, want the table's 6", f.ID, f.Properties["width"])
		}
	}
	ways := laidWays(fitted, sections, same)
	for _, f := range h.lay(ways) {
		rings, ok := f.Geometry.Coordinates.([][][2]float64)
		if !ok {
			continue
		}
		for _, c := range rings[0] {
			if math.Abs(c[1]) < 3-1e-3 {
				t.Errorf("%s has a corner at %v on the carriageway", f.ID, c)
			}
		}
	}
}
