package main

import (
	"image/color"

	"github.com/kjkrol/gram/camera"
	"github.com/kjkrol/gram/plugins/buildings"
	"github.com/kjkrol/gram/plugins/cameras"
	"github.com/kjkrol/gram/plugins/topography/painter"
	"github.com/kjkrol/gram/render"
	"github.com/kjkrol/gram/ui"
)

type mainScene struct {
	arena *arena
}

// the town's buildings: its houses' washes, the colours of the 2054 buildings OpenStreetMap
// tags on Madeira (building:colour), the bright ones softened to pastels, white and cream nearly
// two in three (gram-madeira-square's); the modern blocks white, cream and pale grey; the
// basalt round doors and windows, a block's concrete, the terracotta tiles, a flat roof's
// render
var (
	madeiran = []buildings.Wash{
		{Colour: color.RGBA{R: 247, G: 246, B: 240, A: 255}, Share: 30},
		{Colour: color.RGBA{R: 246, G: 240, B: 212, A: 255}, Share: 34},
		{Colour: color.RGBA{R: 239, G: 210, B: 164, A: 255}, Share: 9},
		{Colour: color.RGBA{R: 239, G: 192, B: 180, A: 255}, Share: 8},
		{Colour: color.RGBA{R: 242, G: 228, B: 162, A: 255}, Share: 7},
		{Colour: color.RGBA{R: 216, G: 215, B: 210, A: 255}, Share: 7},
		{Colour: color.RGBA{R: 183, G: 207, B: 224, A: 255}, Share: 3},
		{Colour: color.RGBA{R: 198, G: 220, B: 188, A: 255}, Share: 2},
	}
	modern = []buildings.Wash{
		{Colour: color.RGBA{R: 247, G: 246, B: 240, A: 255}, Share: 5},
		{Colour: color.RGBA{R: 238, G: 232, B: 214, A: 255}, Share: 3},
		{Colour: color.RGBA{R: 214, G: 214, B: 210, A: 255}, Share: 2},
	}
	limeColor     = color.RGBA{R: 247, G: 246, B: 240, A: 255}
	basaltColor   = color.RGBA{R: 78, G: 76, B: 80, A: 255}
	concreteColor = color.RGBA{R: 168, G: 166, B: 160, A: 255}
	roofColor     = color.RGBA{R: 190, G: 92, B: 60, A: 255}
	flatRoofColor = color.RGBA{R: 196, G: 192, B: 184, A: 255}
	bareColor     = color.RGBA{R: 104, G: 88, B: 72, A: 255}
)

// how steep, in degrees, the land's grass and the ribeiras' banks lie on the level's heights
// before they turn to the bare earth and basalt's colour: the hills and a road's bank, one in
// one and a half, green, the ribeiras' walls bare
const bareSteep = 40

// how much of the window's photograph the land's grass and the banks take from afar: its 10 m
// pixels tell the green hills from the dry and the built, the town's roofs among them
const landPhotographed = 0.35

var (
	panelColor    = color.RGBA{R: 20, G: 24, B: 30, A: 200}
	shallowsColor = color.RGBA{R: 64, G: 164, B: 176, A: 255}
)

// the island's cells: dark lanes, a junction's middle and a roundabout's sectors the lanes'
// asphalt, pavements by the kerb of light stone, those the map draws apart a greyer stone,
// squares and pedestrian streets the sandy calçada, verges and islands of grass greener than
// the ground's, a road's bank the ground's own green, the green strips beside the pavements
// brighter, the land between roads a deeper green, tracks of bare earth, the crossings the white of their stripes, steps a darker grey
// stone, car parks a bluish asphalt, the sea, the streams and the levadas in their water, the
// bridges' light grey concrete and galvanised steel
var cellColors = map[string]color.RGBA{
	EarthCell:      {R: 110, G: 150, B: 75, A: 255},
	SeaCell:        {R: 40, G: 90, B: 170, A: 255},
	LaneCell:       {R: 58, G: 60, B: 66, A: 255},
	PavementCell:   {R: 214, G: 204, B: 184, A: 255},
	YardCell:       {R: 214, G: 204, B: 184, A: 255},
	VergeCell:      {R: 92, G: 156, B: 70, A: 255},
	IslandCell:     {R: 92, G: 156, B: 70, A: 255},
	BankCell:       {R: 110, G: 150, B: 75, A: 255},
	MiddleCell:     {R: 58, G: 60, B: 66, A: 255},
	SectorCell:     {R: 58, G: 60, B: 66, A: 255},
	SquareCell:     {R: 230, G: 214, B: 168, A: 255},
	PedestrianCell: {R: 230, G: 214, B: 168, A: 255},
	SeparatorCell:  {R: 62, G: 116, B: 72, A: 255},
	IsletCell:      {R: 62, G: 116, B: 72, A: 255},
	FootwayCell:    {R: 186, G: 174, B: 152, A: 255},
	GreenCell:      {R: 124, G: 180, B: 72, A: 255},
	TrackCell:      {R: 152, G: 122, B: 84, A: 255},
	CrossingCell:   {R: 236, G: 236, B: 230, A: 255},
	StepsCell:      {R: 132, G: 124, B: 120, A: 255},
	CarParkCell:    {R: 84, G: 92, B: 112, A: 255},
	BuildingCell:   {R: 150, G: 132, B: 110, A: 255},
	StreamCell:     {R: 90, G: 145, B: 205, A: 255},
	ChannelCell:    {R: 90, G: 145, B: 205, A: 255},
	ConcreteCell:   {R: 196, G: 194, B: 188, A: 255},
	SteelCell:      {R: 168, G: 172, B: 176, A: 255},
}

func (m *mainScene) screen() *ui.Element {
	a := m.arena
	for name, d := range details() {
		style := painter.Style{Detail: d}
		if name == EarthCell || name == BankCell {
			style.Steep, style.SteepFrom = bareColor, bareSteep
			style.Photographed = landPhotographed
		}
		a.topography.Style(name, style)
	}
	// a stream running 10.8 m a second down a fall of 1 in 1 (some 1.7 m a second down a
	// ribeira's 1 in 40), its ripples a hand wide, flecked from a fall of 1 in 1000, white from 1
	// in 10; a levada's a third as wide, slow, calm whatever it falls; the sea throwing back as
	// much of the sun as the square game's
	a.topography.Style(StreamCell, painter.Style{
		Shine:  0.9,
		Flow:   10.8,
		Ripple: 0.8,
		Least:  0.3,
	})
	a.topography.Style(ChannelCell, painter.Style{
		Shine:  0.9,
		Flow:   0.25,
		Ripple: 0.3,
		Least:  0.12,
	})
	a.topography.Style(SeaCell, painter.Style{Under: true, Shine: 0.9})
	// the sea hiding all but 1/e of its bed a metre down, the shallows' colour all but gone 30 m
	// down
	a.topography.WithSea(painter.Sea{Clear: 1, Shoal: 30, Shallows: shallowsColor}).
		WithPhotograph(photograph())
	a.topography.WithAtmosphere(a.atmosphere.Read(0))
	a.buildings.WithAir(a.atmosphere.Read(0), a.topography.Read(0))
	a.forest.WithAir(a.atmosphere.Read(0), a.topography.Read(0))
	cam := a.cameras.Write().New(cameras.Isometrically, camera.Config{Zoom: StartZoom})
	if a.fresh {
		cam.CenterOn(StartX, StartY, 0)
	}
	return ui.Layers(
		ui.Image(render.NewFeed(cam, a.world.Read(0).Picture())).
			Input(a.players.Through(a.player)),
		ui.TopMiddle(a.atmosphere.Bar()).Margin(8),
		ui.TopMiddle(a.addresses.Address(cam).Padding(6).Fill(panelColor)).Margin(46),
		ui.MiddleLeft(a.roads.Kinds()).Margin(16),
		ui.TopMiddle(a.roads.Bending()).Margin(48),
		ui.BottomMiddle(a.roads.Reason().Padding(6).Fill(panelColor)).Margin(40),
		ui.Center(a.roads.Window()),
		ui.Center(a.roads.RazeWindow()),
	)
}
