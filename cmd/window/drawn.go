package main

import (
	"github.com/kjkrol/aabbworld/geom"
	msite "github.com/kjkrol/gram/plugins/mosaic/site"
	"github.com/kjkrol/gram/plugins/roads/site"
)

// drawnWays are the ways of a network as the level draws them, laid on the ground and off it:
// each bed's bands between two of its sections, a junction's ground, a bridge's deck whole and
// a square's area. Their places are the window's features' taken by to.
func drawnWays(n *site.Network, win window, to func(pt) pt) *wayIndex {
	height := float64(win.h)
	flat := func(geom.Vec) float32 { return 0 }
	off := msite.OffGround(n, flat)
	on := msite.OnGround(n, flat, off)
	w := &wayIndex{at: map[[2]int][]int{}}
	out := func(v geom.Vec) pt { return to(pt{float64(v.X), height - float64(v.Y)}) }
	mid := func(a, b geom.Vec) pt { return out(geom.NewVec((a.X+b.X)/2, (a.Y+b.Y)/2)) }
	highway := func(stretch int) string {
		if stretch >= 0 && stretch < len(n.Stretches) {
			return n.Stretches[stretch].Highway
		}
		return "footway"
	}
	deck := false
	// a run of bands of one class between two places across, each a row of the bands' edges
	runs := func(bands []msite.Band, a, c []geom.Vec, hw string,
		class func(msite.Kind) (wayClass, bool)) {
		if len(a) <= len(bands) || len(c) <= len(bands) {
			return
		}
		for j := 0; j < len(bands); {
			cl, ok := class(bands[j].Kind)
			k := j + 1
			if !ok {
				j = k
				continue
			}
			for k < len(bands) {
				if o, ok := class(bands[k].Kind); !ok || o != cl {
					break
				}
				k++
			}
			s := wayStrip{quad: []pt{out(a[j]), out(c[j]), out(c[k]), out(a[k])}, class: cl,
				hw: hw, deck: deck}
			if cl == carriageway || cl == pedestrianWay {
				s.a, s.b = mid(a[j], a[k]), mid(c[j], c[k])
			}
			w.add(s)
			j = k
		}
	}
	for bi := range on.Beds {
		b := &on.Beds[bi]
		hw := highway(b.Stretch)
		for i := 1; i < len(b.Sections); i++ {
			runs(b.Bands, b.Sections[i-1].At, b.Sections[i].At, hw, classOf)
		}
	}
	for hi := range on.Hubs {
		for _, tr := range on.Hubs[hi].Middle {
			w.add(wayStrip{quad: []pt{out(tr[0]), out(tr[1]), out(tr[2])}, class: carriageway,
				hw: "junction"})
		}
	}
	for pi := range on.Plazas {
		p := &on.Plazas[pi]
		park := p.Kind == msite.CarPark
		if p.Kind != msite.Square && p.Kind != msite.Pedestrian && !park || len(p.Outline) < 3 {
			continue
		}
		ring := make([]pt, len(p.Outline))
		for i, v := range p.Outline {
			ring[i] = out(v)
		}
		w.add(wayStrip{quad: ring, class: squareWay, hw: "pedestrian", park: park})
	}
	// no building stands on a bridge's deck, whatever its bands, nor within deckClear of it
	whole := func(msite.Kind) (wayClass, bool) { return carriageway, true }
	deck = true
	for di := range off.Decks {
		d := &off.Decks[di]
		if d.Tube || len(d.Bands) == 0 {
			continue
		}
		row := func(s float32) []geom.Vec {
			at, left := d.Along(s)
			r := make([]geom.Vec, 0, len(d.Bands)+1)
			for j, b := range d.Bands {
				from, to := b.From, b.To
				if j == 0 {
					from -= deckClear
					r = append(r, geom.NewVec(at.X+left.X*from, at.Y+left.Y*from))
				}
				if j == len(d.Bands)-1 {
					to += deckClear
				}
				r = append(r, geom.NewVec(at.X+left.X*to, at.Y+left.Y*to))
			}
			return r
		}
		hw := highway(d.Stretch)
		long := d.Length()
		steps := max(1, int(long/deckStep))
		prev := row(0)
		for i := 1; i <= steps; i++ {
			next := row(long * float32(i) / float32(steps))
			runs(d.Bands, prev, next, hw, whole)
			prev = next
		}
	}
	return w
}

// deckStep is how far apart along a bridge's deck its strips end, and deckClear how far from
// its edges a building keeps, metres
const (
	deckStep  = 4
	deckClear = 2
)

// classOf is the class of a way's strip a drawn band is, false one a building may stand on
func classOf(k msite.Kind) (wayClass, bool) {
	switch k {
	case msite.Lane, msite.Track, msite.Middle, msite.Sector, msite.Crossing:
		return carriageway, true
	case msite.Pavement, msite.Footway, msite.Steps:
		return walkway, true
	case msite.Pedestrian:
		return pedestrianWay, true
	}
	return 0, false
}
