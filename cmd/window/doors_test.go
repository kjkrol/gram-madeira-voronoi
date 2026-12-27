package main

import (
	"math"
	"strings"
	"testing"

	"github.com/kjkrol/gram/plugins/board/mapfile"
)

var doorSections = map[string]mapfile.Section{
	"residential": {Lanes: 2, Lane: 3, Walk: 2, Kerb: 0.12, Verge: 1.5},
	"trunk":       {Lanes: 2, Lane: 3.5},
	"footway":     {Lane: 2, Verge: 0.5},
}

// the door and the path of the one building laid
func doorAndPath(t *testing.T, out []feature) (pt, [][2]float64) {
	t.Helper()
	var door pt
	var path [][2]float64
	doors := 0
	for _, f := range out {
		switch c := f.Geometry.Coordinates.(type) {
		case [2]float64:
			door, doors = pt{c[0], c[1]}, doors+1
		case [][2]float64:
			if strings.HasPrefix(f.ID, "path/") {
				path = c
			}
		}
	}
	if doors != 1 {
		t.Fatalf("%d doors, want one", doors)
	}
	return door, path
}

func TestDoorFacesWhatIsWalkedNotTheExpresswayNearer(t *testing.T) {
	ways := laidWays([]feature{
		{"Feature", "fast", map[string]string{"highway": "trunk"},
			geometry{"LineString", [][2]float64{{-60, 0}, {60, 0}}}},
		{"Feature", "walk", map[string]string{"highway": "footway", "footway": "sidewalk"},
			geometry{"LineString", [][2]float64{{-60, 20}, {60, 20}}}},
	}, doorSections, same)
	h := testHouses(building{id: "building/way/1", tags: map[string]string{"building": "yes"},
		shape: box(-5, 5, 5, 18.8)})
	h.ways.add(bandSeg{pt{-60, 0}, pt{60, 0}, 3.5})
	door, path := doorAndPath(t, h.lay(ways))
	if math.Abs(door.y-18.8) > 1e-3 || path != nil {
		t.Errorf("the door at %v with the path %v, want it on the wall by the footway with none",
			door, path)
	}
	if h.t.doorsOnto != 1 {
		t.Errorf("%d doors told to open onto what is walked, want the one", h.t.doorsOnto)
	}
}

func TestDoorSetBackFromItsStreetHasAPathLaidToIt(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	h := testHouses(building{id: "building/way/1", tags: map[string]string{"building": "yes"},
		shape: box(-5, 10, 5, 20)})
	door, path := doorAndPath(t, h.lay(ways))
	if math.Abs(door.y-10) > 1e-3 || len(path) != 2 {
		t.Fatalf("the door at %v with the path %v, want it facing the street with a straight "+
			"path", door, path)
	}
	if from, to := path[0], path[1]; math.Abs(from[1]-10) > 1e-3 || to[1] > 3 || to[1] < 2 ||
		math.Abs(to[0]-from[0]) > 1e-3 {
		t.Errorf("the path from %v to %v, want it from the sill straight onto the street's edge "+
			"3 m from its middle", from, to)
	}
	if h.t.doorsByPath != 1 {
		t.Errorf("%d doors told to have a path, want the one", h.t.doorsByPath)
	}
}

func TestDoorWalledInByOtherBuildingsHasNoPath(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	yes := map[string]string{"building": "yes"}
	h := testHouses(
		building{id: "building/way/1", tags: yes, shape: box(-4, 30, 4, 38)},
		building{id: "building/way/2", tags: map[string]string{"building": "shed"},
			shape: box(-30, 10, 30, 20)})
	out := h.lay(ways)
	for _, f := range out {
		if strings.HasPrefix(f.ID, "path/") {
			if c := f.Geometry.Coordinates.([][2]float64); math.Abs(c[len(c)-1][0]) < 30 {
				t.Errorf("a path ends at %v, through the building between it and the street",
					c[len(c)-1])
			}
		}
	}
}

func TestDoorFacesNoBridgesDeck(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	// a deck over the street's north side, a house north of it within the deck's sight
	ways.add(wayStrip{quad: []pt{{-60, 1}, {60, 1}, {60, 9}, {-60, 9}}, class: carriageway,
		hw: "trunk", deck: true})
	h := testHouses(building{id: "building/way/1", tags: map[string]string{"building": "yes"},
		shape: box(-5, 11, 5, 20)})
	door, path := doorAndPath(t, h.lay(ways))
	if math.Abs(door.y-11) < 1e-3 {
		t.Errorf("the door at %v faces the deck (the path %v)", door, path)
	}
}

func TestWingBehindTakesNoDoorOrPathOfItsOwn(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	// an L: the front on the street's edge, a wing behind it standing out to the east
	h := testHouses(building{id: "building/way/1", tags: map[string]string{"building": "yes"},
		shape: shape{outer: []pt{{-10, 3.2}, {10, 3.2}, {10, 12}, {20, 12}, {20, 24}, {-10, 24}}}})
	out := h.lay(ways)
	doors, paths := 0, 0
	for _, f := range out {
		switch {
		case strings.HasPrefix(f.ID, "entrance/"):
			doors++
		case strings.HasPrefix(f.ID, "path/"):
			paths++
		}
	}
	if doors != 1 || paths != 0 {
		t.Errorf("%d doors and %d paths of %d rectangles, want the one door on the street",
			doors, paths, h.t.wings)
	}
}

func TestSlenderWingStandsNotAndASlenderBuildingIsAShed(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	yes := map[string]string{"building": "yes"}
	// a hall with a strip 2.4 m wide along its side, and a building 2.6 m wide alone
	h := testHouses(
		building{id: "building/way/1", tags: yes, shape: shape{outer: []pt{
			{-10, 10}, {10, 10}, {10, 30}, {-10, 30}, {-10, 50}, {-12.4, 50}, {-12.4, 10}}}},
		building{id: "building/way/2", tags: yes, shape: box(40, 10, 42.6, 24)})
	kinds := map[string]string{}
	for _, f := range h.lay(ways) {
		if _, ok := f.Geometry.Coordinates.([][][2]float64); ok {
			kinds[f.ID] = f.Properties["building"]
		}
	}
	if len(kinds) != 2 || kinds["building/way/1"] == shedTag || kinds["building/way/2"] != shedTag {
		t.Errorf("laid %v (%d rectangles left out), want the hall alone of the first and the "+
			"second a shed", kinds, h.t.slender)
	}
}
