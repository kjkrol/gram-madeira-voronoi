package main

import (
	"math"
	"testing"
)

// a ring turned by an angle about the origin
func turnedRing(by float64, ps ...pt) []pt {
	out := make([]pt, len(ps))
	for i, p := range ps {
		out[i] = pt{p.x*math.Cos(by) - p.y*math.Sin(by), p.x*math.Sin(by) + p.y*math.Cos(by)}
	}
	return out
}

func TestAdjoiningBuildingsStandOneWayWallToWall(t *testing.T) {
	ways := laidWays([]feature{testStreet()}, testSections, same)
	yes := map[string]string{"building": "yes"}
	// two houses sharing a wall askew: the wall between them leans, so each one's own
	// rectangle turns its own way and stands off the other's
	h := testHouses(
		building{id: "building/way/1", tags: yes, shape: shape{outer: []pt{
			{-10, 10}, {0, 10}, {1, 22}, {-10, 22}}}},
		building{id: "building/way/2", tags: yes, shape: shape{outer: []pt{
			{0, 10}, {12, 10.6}, {12, 22.6}, {1, 22}}}})
	walls := adjoining(h.bs)
	if !walls[[2]int{0, 1}] || len(walls) != 1 {
		t.Fatalf("adjoining %v, want the two", walls)
	}
	if rows, rowed := inRows(h.bs, walls); rows != 1 || rowed != 2 {
		t.Fatalf("%d buildings in %d rows, want the two in one", rowed, rows)
	}
	a, b := h.bs[0].wings, h.bs[1].wings
	if len(a) != 1 || len(b) != 1 {
		t.Fatalf("%d and %d rectangles, want one each", len(a), len(b))
	}
	if _, _, _, gap, ok := facing(a[0], b[0]); !ok || math.Abs(gap) > joinNone {
		t.Errorf("the two face each other %v, %.2f m apart: want them on one line", ok, gap)
	}
	h.lay(ways)
	if h.t.left != 0 {
		t.Errorf("%d pairs left apart, want none", h.t.left)
	}
}

func TestFacingWallsOfAdjoiningRectanglesArePutOnOneLine(t *testing.T) {
	ls := []laidRect{{r: rectOf(0, 0, 10, 12), owner: 0}, {r: rectOf(10.6, 1, 20, 12), owner: 1},
		{r: rectOf(30, 0, 40, 12), owner: 2}}
	walls := map[[2]int]bool{{0, 1}: true}
	if n, worst := unjoined(ls, walls); n != 1 || math.Abs(worst-0.6) > 1e-9 {
		t.Fatalf("%d pairs apart, the worst by %.2f: want the one by 0.6", n, worst)
	}
	if moved := joined(ls, walls, func(rect) bool { return true }); moved != 2 {
		t.Fatalf("%d walls moved, want the two", moved)
	}
	a, b := ls[0].r, ls[1].r
	if east, west := a.mid.x+a.hu, b.mid.x-b.hu; math.Abs(east-10.3) > 1e-9 ||
		math.Abs(west-10.3) > 1e-9 || math.Abs(a.mid.x-a.hu) > 1e-9 ||
		math.Abs(b.mid.x+b.hu-20) > 1e-9 {
		t.Errorf("the walls at %.2f and %.2f of %+v and %+v, want both at 10.3 and the far "+
			"walls where they stood", east, west, a, b)
	}
	if n, _ := unjoined(ls, walls); n != 0 {
		t.Errorf("%d pairs left apart", n)
	}
}

func TestBuildingsApartOrAskewKeepTheirOwnWay(t *testing.T) {
	yes := map[string]string{"building": "yes"}
	h := testHouses(
		building{id: "building/way/1", tags: yes, shape: box(-10, 10, 0, 22)},
		building{id: "building/way/2", tags: yes, shape: box(1.5, 10, 12, 22)},
		building{id: "building/way/3", tags: yes, shape: shape{outer: turnedRing(0.5,
			pt{40, 0}, pt{50, 0}, pt{50, 12}, pt{40, 12})}},
		building{id: "building/way/4", tags: yes, shape: shape{outer: turnedRing(0.5,
			pt{50, 0}, pt{50, 12}, pt{58.5, 3.5})}})
	walls := adjoining(h.bs)
	if walls[[2]int{0, 1}] {
		t.Errorf("two buildings 1.5 m apart told to share a wall")
	}
	if !walls[[2]int{2, 3}] {
		t.Fatalf("adjoining %v, want the third and the fourth", walls)
	}
	if rows, rowed := inRows(h.bs, walls); rows != 0 || rowed != 0 {
		t.Errorf("%d buildings in %d rows, want none: the fourth's walls lie another way", rowed,
			rows)
	}
}
