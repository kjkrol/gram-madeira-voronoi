package main

import (
	"image/color"

	"github.com/kjkrol/gram/camera"
	"github.com/kjkrol/gram/plugins/cameras"
	"github.com/kjkrol/gram/plugins/light"
	"github.com/kjkrol/gram/plugins/mosaic"
	"github.com/kjkrol/gram/render"
	"github.com/kjkrol/gram/ui"
)

type mainScene struct {
	arena *arena
}

var skyColor = color.RGBA{R: 150, G: 186, B: 220, A: 255}

// a sun of mid-morning over the Atlantic, from the south-east
var sun = light.Distant{
	Dir:          [3]float32{0.6, 0.35, 0.72},
	Strength:     0.75,
	Ambient:      0.38,
	Color:        [3]float32{1, 0.96, 0.88},
	AmbientColor: [3]float32{0.82, 0.88, 1},
}

// the board's cells as the town's own: dark lanes, a junction's middle and a roundabout's
// sectors a warmer asphalt, pavements, squares and pedestrian streets of light stone, verges,
// separators and islands of grass greener than the ground's
var look = mosaic.Look{Colors: [mosaic.Kinds]color.RGBA{
	mosaic.Ground:      {R: 128, G: 140, B: 96, A: 255},
	mosaic.Carriageway: {R: 58, G: 60, B: 66, A: 255},
	mosaic.Pavement:    {R: 214, G: 204, B: 184, A: 255},
	mosaic.Verge:       {R: 92, G: 156, B: 70, A: 255},
	mosaic.Roadside:    {R: 120, G: 136, B: 92, A: 255},
	mosaic.Crossing:    {R: 122, G: 92, B: 78, A: 255},
}}

func (m *mainScene) screen() *ui.Element {
	a := m.arena
	a.light.WithDistant(sun)
	a.ground.SetLook(look)
	cam := a.cameras.Write().New(cameras.Isometrically, camera.Config{Zoom: StartZoom})
	return ui.Layers(
		ui.Blank().Fill(skyColor),
		ui.Image(render.NewFeed(cam, a.world.Read(0).Picture())).
			Input(a.players.Through(a.player)),
	)
}
