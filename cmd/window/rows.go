package main

import (
	"math"
	"slices"
)

// How the map's buildings sharing a wall stand wall to wall, metres: how near two outlines'
// walls lie to be one and over what length, how far a building's walls may lie from its row's
// way for it to take that way and how much more of it that may lay wrong, a share of its area;
// the widest gap or overlap between two adjoining rectangles' walls put on one line, the least
// length they face each other over, and the least of a gap that is one.
const (
	wallShared = 0.3
	wallLeast  = 2.0
	wallEvery  = 0.5
	rowTurn    = 15 * math.Pi / 180
	rowMisfit  = 0.25
	joinGap    = 2.0
	joinLeast  = 1.0
	joinNone   = 0.05
	wallCell   = 8.0
)

// laid are a shape's rectangles and how much of it they lay wrong: its wings, or its one
// rectangle where they lay too much of it wrong
func (s shape) laid(m moments) ([]rect, float64) {
	wings, miss := s.wings(splitDepth)
	if len(wings) > 1 && miss > misfit*m.a {
		r := fitted(s, m)
		return []rect{r}, m.a - s.within(r)
	}
	return wings, miss
}

// adjoining are the pairs of buildings whose outlines share a wall, the lower index first
func adjoining(bs []building) map[[2]int]bool {
	type edge struct {
		a, b  pt
		owner int
	}
	var edges []edge
	at := map[[2]int][]int{}
	cell := func(p pt) [2]int {
		return [2]int{int(math.Floor(p.x / wallCell)), int(math.Floor(p.y / wallCell))}
	}
	for i, b := range bs {
		for k, p := range b.shape.outer {
			q := b.shape.outer[(k+1)%len(b.shape.outer)]
			lo := cell(pt{min(p.x, q.x) - wallShared, min(p.y, q.y) - wallShared})
			hi := cell(pt{max(p.x, q.x) + wallShared, max(p.y, q.y) + wallShared})
			for x := lo[0]; x <= hi[0]; x++ {
				for y := lo[1]; y <= hi[1]; y++ {
					at[[2]int{x, y}] = append(at[[2]int{x, y}], len(edges))
				}
			}
			edges = append(edges, edge{p, q, i})
		}
	}
	shared := map[[2]int]float64{}
	for i, b := range bs {
		for k, p := range b.shape.outer {
			q := b.shape.outer[(k+1)%len(b.shape.outer)]
			n := max(1, int(p.dist(q)/wallEvery))
			for s := range n {
				x := lerp(p, q, (float64(s)+0.5)/float64(n))
				var near []int
				for _, e := range at[cell(x)] {
					o := edges[e].owner
					if o != i && !slices.Contains(near, o) &&
						segNearest(x, edges[e].a, edges[e].b).dist(x) <= wallShared {
						near = append(near, o)
					}
				}
				for _, o := range near {
					shared[[2]int{min(i, o), max(i, o)}] += p.dist(q) / float64(n)
				}
			}
		}
	}
	out := map[[2]int]bool{}
	for pair, l := range shared {
		// counted from either side
		if l >= 2*wallLeast {
			out[pair] = true
		}
	}
	return out
}

// quarter is how far one way lies from another, both told modulo a right angle
func quarter(a, b float64) float64 {
	return math.Abs(math.Remainder(a-b, math.Pi/2))
}

// inRows lays the buildings of a row one way: those whose outlines share walls and whose own
// walls lie within rowTurn of each other take the way their walls run together, each weighed
// by its area, but one the way lays more wrong by rowMisfit of its area. It tells the rows and
// the buildings laid so.
func inRows(bs []building, walls map[[2]int]bool) (rows, rowed int) {
	own := make([]float64, len(bs))
	root := make([]int, len(bs))
	for i := range bs {
		own[i], root[i] = wallsOf(bs[i].shape.outer), i
	}
	var find func(int) int
	find = func(i int) int {
		if root[i] != i {
			root[i] = find(root[i])
		}
		return root[i]
	}
	pairs := make([][2]int, 0, len(walls))
	for p := range walls {
		pairs = append(pairs, p)
	}
	slices.SortFunc(pairs, func(a, b [2]int) int {
		if a[0] != b[0] {
			return a[0] - b[0]
		}
		return a[1] - b[1]
	})
	for _, p := range pairs {
		if quarter(own[p[0]], own[p[1]]) <= rowTurn {
			root[find(p[0])] = find(p[1])
		}
	}
	members := map[int][]int{}
	for i := range bs {
		members[find(i)] = append(members[find(i)], i)
	}
	for i := range bs {
		row := members[i]
		if len(row) < 2 {
			continue
		}
		var sin, cos float64
		for _, k := range row {
			sin += bs[k].area * math.Sin(4*own[k])
			cos += bs[k].area * math.Cos(4*own[k])
		}
		axis := math.Atan2(sin, cos) / 4
		took := 0
		for _, k := range row {
			b := &bs[k]
			if quarter(own[k], axis) > rowTurn {
				continue
			}
			s := b.shape
			s.axis, s.rowed = axis, true
			wings, miss := s.laid(s.moments())
			if miss > b.miss+rowMisfit*b.area {
				continue
			}
			b.shape, b.wings, b.miss = s, wings, miss
			took++
		}
		if took > 1 {
			rows, rowed = rows+1, rowed+took
		}
	}
	return rows, rowed
}

// facing is how two rectangles lying one way face each other: the way from the first to the
// second across the walls between them, their halves along it, how far apart the walls
// stand, less than nothing one in the other, and over what length they face each other; false
// for two lying two ways or facing each other over less than joinLeast
func facing(a, b rect) (n pt, ha, hb, gap float64, ok bool) {
	if math.Abs(math.Remainder(math.Atan2(a.u.y, a.u.x)-math.Atan2(b.u.y, b.u.x),
		math.Pi/2)) > 1e-3 {
		return pt{}, 0, 0, 0, false
	}
	half := func(r rect, n pt) float64 {
		if math.Abs(n.dot(r.u)) > 0.5 {
			return r.hu
		}
		return r.hv
	}
	d := b.mid.sub(a.mid)
	best := math.Inf(1)
	for _, axis := range [2]pt{a.u, a.v} {
		across := pt{-axis.y, axis.x}
		w := d.dot(axis)
		if w < 0 {
			axis, w = axis.mul(-1), -w
		}
		g := w - half(a, axis) - half(b, axis)
		over := half(a, across) + half(b, across) - math.Abs(d.dot(across))
		over = min(over, 2*half(a, across), 2*half(b, across))
		if over >= joinLeast && math.Abs(g) < math.Abs(best) {
			n, ha, hb, gap, best, ok = axis, half(a, axis), half(b, axis), g, g, true
		}
	}
	return n, ha, hb, gap, ok
}

// unjoined counts the pairs of adjoining buildings' rectangles whose walls facing each other
// stand apart, or one within the other, by more than joinNone and no more than joinGap, with
// the most of it
func unjoined(ls []laidRect, walls map[[2]int]bool) (int, float64) {
	n, worst := 0, 0.0
	eachFacing(ls, walls, func(i, j int) {
		if _, _, _, gap, ok := facing(ls[i].r, ls[j].r); ok && math.Abs(gap) > joinNone &&
			math.Abs(gap) <= joinGap {
			n, worst = n+1, max(worst, math.Abs(gap))
		}
	})
	return n, worst
}

// eachFacing tells every pair of rectangles of two adjoining buildings, in the order laid
func eachFacing(ls []laidRect, walls map[[2]int]bool, fn func(i, j int)) {
	of := map[int][]int{}
	for i, l := range ls {
		of[l.owner] = append(of[l.owner], i)
	}
	pairs := make([][2]int, 0, len(walls))
	for p := range walls {
		pairs = append(pairs, p)
	}
	slices.SortFunc(pairs, func(a, b [2]int) int {
		if a[0] != b[0] {
			return a[0] - b[0]
		}
		return a[1] - b[1]
	})
	for _, p := range pairs {
		for _, i := range of[p[0]] {
			for _, j := range of[p[1]] {
				fn(i, j)
			}
		}
	}
}

// joined puts the walls two adjoining buildings' rectangles face each other with on one line,
// halfway between them, a wall put on a line before staying on it and none moved to where its
// rectangle fits no more; it tells the walls moved
func joined(ls []laidRect, walls map[[2]int]bool, fits func(rect) bool) int {
	type wall struct {
		rect int
		way  [2]int
	}
	set := map[wall]bool{}
	// a wall the way n of a rectangle, told by the way's signs along the world's axes rounded
	wallOf := func(i int, n pt) wall {
		return wall{i, [2]int{int(math.Round(n.x * 1000)), int(math.Round(n.y * 1000))}}
	}
	move := func(r *rect, n pt, by float64) bool {
		h := &r.hu
		if math.Abs(n.dot(r.u)) <= 0.5 {
			h = &r.hv
		}
		if *h+by/2 < houseWide/2 {
			return false
		}
		was := *r
		*h += by / 2
		r.mid = r.mid.add(n.mul(by / 2))
		if by > 0 && !fits(*r) {
			*r = was
			return false
		}
		return true
	}
	moved := 0
	eachFacing(ls, walls, func(i, j int) {
		a, b := &ls[i].r, &ls[j].r
		n, _, _, gap, ok := facing(*a, *b)
		if !ok || math.Abs(gap) <= 0.005 || math.Abs(gap) > joinGap {
			return
		}
		back := n.mul(-1)
		wa, wb := wallOf(i, n), wallOf(j, back)
		switch {
		case set[wa] && set[wb]:
			return
		case set[wa]:
			if move(b, back, gap) {
				moved++
			}
		case set[wb]:
			if move(a, n, gap) {
				moved++
			}
		default:
			if move(a, n, gap/2) {
				moved++
			}
			if move(b, back, gap/2) {
				moved++
			}
		}
		set[wa], set[wb] = true, true
	})
	return moved
}
