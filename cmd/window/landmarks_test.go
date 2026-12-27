package main

import (
	"math"
	"testing"
)

func TestALandmarksBoxLiesAlongItsWallsTheWayItsModelHeads(t *testing.T) {
	// a cross turned 30° towards the south, its long arm 40 m, its short one 20 m
	turn := 30 * math.Pi / 180
	u, v := pt{math.Cos(turn), math.Sin(turn)}, pt{-math.Sin(turn), math.Cos(turn)}
	at := func(a, b float64) pt { return pt{100, 200}.add(u.mul(a)).add(v.mul(b)) }
	cross := shape{outer: []pt{at(-20, -3), at(-4, -3), at(-4, -10), at(4, -10), at(4, -3),
		at(20, -3), at(20, 3), at(4, 3), at(4, 10), at(-4, 10), at(-4, 3), at(-20, 3)}}
	for _, c := range []struct {
		toward float64
		u      pt
	}{
		{20, u},
		{-50, pt{v.x * -1, v.y * -1}},
	} {
		r := (&landmark{toward: c.toward}).box(cross)
		if d := r.mid.sub(pt{100, 200}); math.Hypot(d.x, d.y) > 1e-6 {
			t.Errorf("towards %v: the box's middle %v, want the cross's", c.toward, r.mid)
		}
		if math.Hypot(r.u.x-c.u.x, r.u.y-c.u.y) > 1e-6 {
			t.Errorf("towards %v: the box heads %v, want %v", c.toward, r.u, c.u)
		}
		for _, p := range cross.outer {
			d := p.sub(r.mid)
			if math.Abs(d.dot(r.u)) > r.hu+1e-6 || math.Abs(d.dot(r.v)) > r.hv+1e-6 {
				t.Errorf("towards %v: the outline's corner %v lies out of the box", c.toward, p)
			}
		}
	}
}

func TestAPlaceInTheBoxOfAnOutlineButOutOfItIsNotHeld(t *testing.T) {
	cross := []pt{{-20, -3}, {-4, -3}, {-4, -10}, {4, -10}, {4, -3}, {20, -3}, {20, 3}, {4, 3},
		{4, 10}, {-4, 10}, {-4, 3}, {-20, 3}}
	for p, want := range map[pt]bool{{0, 0}: true, {15, 0}: true, {0, 8}: true, {15, 8}: false,
		{-15, -8}: false, {30, 0}: false} {
		if got := holds(cross, p); got != want {
			t.Errorf("%v held %v, want %v", p, got, want)
		}
	}
}
