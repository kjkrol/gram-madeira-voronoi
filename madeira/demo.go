package main

import (
	"flag"
	"log"
	"time"

	"github.com/kjkrol/ceremony/act"
	"github.com/kjkrol/ceremony/cond"
	"github.com/kjkrol/goke/v3"
	"github.com/kjkrol/gram"
	"github.com/kjkrol/gram/control"
	"github.com/kjkrol/gram/entity/kind"
	"github.com/kjkrol/gram/game"
	"github.com/kjkrol/gram/game/stage"
	"github.com/kjkrol/gram/lod"
	"github.com/kjkrol/gram/plugins/addresses"
	"github.com/kjkrol/gram/plugins/atmosphere"
	"github.com/kjkrol/gram/plugins/atmosphere/calendar"
	"github.com/kjkrol/gram/plugins/atmosphere/celestial"
	"github.com/kjkrol/gram/plugins/atmosphere/climate"
	"github.com/kjkrol/gram/plugins/atmosphere/climate/weather"
	"github.com/kjkrol/gram/plugins/atmosphere/sky"
	"github.com/kjkrol/gram/plugins/board"
	"github.com/kjkrol/gram/plugins/board/cell"
	"github.com/kjkrol/gram/plugins/board/mapfile"
	"github.com/kjkrol/gram/plugins/bridges"
	"github.com/kjkrol/gram/plugins/buildings"
	"github.com/kjkrol/gram/plugins/cameras"
	"github.com/kjkrol/gram/plugins/collision"
	"github.com/kjkrol/gram/plugins/driving"
	"github.com/kjkrol/gram/plugins/forest"
	"github.com/kjkrol/gram/plugins/gravity"
	"github.com/kjkrol/gram/plugins/interiors"
	"github.com/kjkrol/gram/plugins/light"
	"github.com/kjkrol/gram/plugins/motion"
	"github.com/kjkrol/gram/plugins/navigation"
	"github.com/kjkrol/gram/plugins/players"
	"github.com/kjkrol/gram/plugins/roads"
	roadsite "github.com/kjkrol/gram/plugins/roads/site"
	"github.com/kjkrol/gram/plugins/selection"
	"github.com/kjkrol/gram/plugins/telemetry"
	"github.com/kjkrol/gram/plugins/topography"
	"github.com/kjkrol/gram/plugins/underground"
	"github.com/kjkrol/gram/plugins/world"
	"github.com/kjkrol/gram/ui"
	"github.com/kjkrol/uid"
)

const (
	TPS          = 60
	ScreenWidth  = 1280
	ScreenHeight = 800
	// where the camera starts, metres east and south of the window's north-west corner: over the
	// square of the Sé, Funchal's cathedral, and its scale there, pixels a metre
	StartX    = 1046
	StartY    = 2000
	StartZoom = 4
	// a camera's square of ground and the 64 by 32 pixels' diamond it is drawn as, metres, and how
	// far a metre of height lifts a point in pixels the diamond's: as a metre of ground across
	// the view (64 / (8·√2)) seen at the 2:1 view's 30 degrees (cos 30°), the hills as steep as
	// they are
	CameraCell = 8
	HeightUnit = 4.9
	// how far behind a ridden walker the camera rides and how high over him, metres
	ArmMetres = 20
	ArmPitch  = 20
	// the town's buildings, their doors and rooms, and whoever walks among them
	MaxEntCount = 65536
	// the largest box the world holds, metres: a building's, cmd/window laying none longer
	// than 60 m
	MaxSize = 64
	// a sector's side in the space's buckets: 128 m, a bucket of a world holding boxes of 64 m
	SectorBuckets = 1
	TileSide      = 512
	// how near the points of the ground told from afar stand at the least, metres: a triangle
	// of it about two pixels at the cameras' farthest
	FarApart = 16
)

// the window's size, metres, its level's own
var WorldWidth, WorldHeight = windowSize()

// a world unit is a metre of the island, and so are the walkers on it
var scale = world.Scale{Metres: 1}

type arena struct {
	world      *world.Plugin
	motion     *motion.Plugin
	collision  *collision.Plugin
	light      *light.Plugin
	board      *board.Plugin
	gravity    *gravity.Plugin
	topography *topography.Plugin
	roads      *roads.Plugin
	bridges    *bridges.Plugin
	tunnels    *underground.Plugin
	forest     *forest.Plugin
	interiors  *interiors.Plugin
	buildings  *buildings.Plugin
	addresses  *addresses.Plugin
	selection  *selection.Plugin
	driving    *driving.Plugin
	nav        *navigation.Plugin
	atmosphere *atmosphere.Plugin
	cameras    *cameras.Plugin
	tele       *telemetry.Plugin
	players    *players.Plugin

	player *players.Player
	// whether the game began afresh, its camera put over the town's middle then
	fresh bool
}

func main() {
	baking := flag.Bool("bake", false,
		"bakes the level where the game reads it, unless it lies there already, and quits")
	flag.Parse()
	if *baking {
		if err := bake(); err != nil {
			log.Fatal(err)
		}
		return
	}
	props := game.Props{
		Title: "Madeira on the mosaic",
		Description: "Funchal from the harbour up to the VR1, 2 by 2.5 km of Madeira on a " +
			"ground laid as a mosaic of cells round points, its roads OpenStreetMap's own lines " +
			"lying on it as bands, as wide as their kinds and their lanes say: the town's " +
			"streets with their pavements and crossings, its pedestrian streets and squares, " +
			"its steps and car parks, the roundabouts, and the VR1's two carriageways on their " +
			"viaducts over the ribeiras and into their tunnels, its slip roads climbing to it; " +
			"the streets' names along them and the houses' numbers over their doors (F10). " +
			"Walkers as big as people stand in the town: a click selects one, a right click " +
			"sends the selected along the pavements and across the crossings, C follows one " +
			"and V rides him, WSAD walking him then. Shift+R takes a road in hand (1 to 0 or " +
			"the window choose its kind, its ends clicked, then the points it bends through, " +
			"OK builds it), Shift+B a bridge, Shift+T a tunnel, Shift+X razes; Shift+N puts " +
			"a walker under the cursor; F10 the settings, K the keys.",
		ScreenWidth: ScreenWidth, ScreenHeight: ScreenHeight, Resizable: true,
		TargetTPS: TPS,
	}
	a := &arena{}
	madeira := stage.New(MadeiraStage).
		World(world.Config{
			Scale:    scale,
			Space:    world.SpaceCfg{Width: uint32(WorldWidth), Height: uint32(WorldHeight)},
			Entities: world.EntitiesCfg{MaxCount: MaxEntCount, MaxSize: MaxSize},
			Sectors:  world.SectorsCfg{Buckets: SectorBuckets},
			LOD: lod.Ladder{
				// a metre in 40 pixels is the close scale, in 6 the standard one, under 0.6
				// the ground told from afar
				Scales: [lod.Levels - 1]float32{40, 16, 6, 2.5, 0.6, 0},
			},
			Heights: true,
		}).
		Plugins(a.makePlugins).
		Figures(a.defineFigures).
		Players(a.definePlayer).
		Rules(a.defineRules).
		Controls(a.bindKeys).
		Spawn(a.spawn).
		Scenes(a.defineScenes).
		Shows(MainScene, telemetry.SceneName).
		Update(a.update)
	gram.Run(game.New(props, madeira))
}

// windowSize is the size of the window the level holds, its manifest's
func windowSize() (float32, float32) {
	level, err := mapfile.Load(levelFiles, "level/level.yaml")
	if err != nil {
		panic("the window's level is not there: make window writes it: " + err.Error())
	}
	return level.Width, level.Height
}

// mapped are the features of the window's map, its streets' names and its houses' numbers
// among their tags
func mapped() []mapfile.Feature {
	level, err := mapfile.Load(levelFiles, "level/level.yaml")
	if err != nil {
		panic("the window's level is not there: make window writes it: " + err.Error())
	}
	return level.Features
}

func (a *arena) makePlugins(w *world.Plugin) {
	a.world = w
	a.fresh = false
	dir, err := levelDir()
	if err != nil {
		panic(err)
	}
	cells, err := cells(dir)
	if err != nil {
		panic("the level does not lie baked: make level bakes it: " + err.Error())
	}
	a.motion = motion.NewPlugin(a.world)
	a.collision = collision.NewPlugin(a.world, a.motion)
	a.light = light.NewPlugin(a.world, light.Config{LampShadows: true})
	a.board = board.NewPlugin(cells, &cell.MultipleOccupancy{}, a.world).
		WithMotion(a.motion, madeira{cell.DefaultHiking}).
		WithCollision(a.collision)
	a.board.Write().ShowGrid(false)
	a.gravity = gravity.NewPlugin(a.world, a.motion, gravity.Config{}).
		WithSurfaces(a.board.Read(0).Footing)
	a.topography = topography.NewPlugin(a.world, a.board, a.light,
		topography.Config{Under: underground.Roof})
	a.roads = roads.NewPlugin(a.world, a.board, roads.Config{
		Kind:   ResidentialHighway,
		Kinds:  highways,
		Tariff: tariff,
		Baking: bakedBy(),
	}).WithPatcher(a.topography.Write())
	a.bridges = bridges.NewPlugin(a.world, a.board, bridges.Config{})
	a.tunnels = underground.NewPlugin(a.world, a.board, underground.Config{})
	a.forest = forest.NewPluginWith(a.world, a.board, forest.Config{Clear: treeClear}).
		WithLight(a.light)
	a.interiors = interiors.NewPlugin(a.world, a.board)
	a.buildings = buildings.NewPlugin(a.world, a.board).
		WithRooms(a.interiors).
		WithCollision(a.collision).
		WithLight(a.light)
	a.world.Write().Outlines().Fits(buildings.Door, roads.Outline)
	a.selection = selection.NewPlugin(a.world)
	a.driving = driving.NewPlugin(a.world, a.motion, a.selection).WithGround(a.board)
	a.nav = navigation.NewPlugin(a.board, a.world, a.motion, a.selection, a.driving).
		WithCollision(a.collision).
		WithSpacing(navigation.BodySpacing)
	a.atmosphere = atmosphere.NewPlugin(a.world, a.light, atmosphere.Config{
		// a summer's morning, ten o'clock, the year's days the Earth's
		Calendar: calendar.Config{
			Start:  10 * time.Hour,
			Season: calendar.Summer,
			Year:   calendar.EarthYear,
		},
		// the sun at noon in the south, as over the island: Funchal faces it
		Sky: sky.Config{NoonWay: celestial.South},
		Climate: climate.Config{
			Zone:  climate.Mediterranean,
			Start: weather.Clear,
			Seed:  uint64(time.Now().UnixNano()),
		},
		Running: &atmosphere.Running{
			Day:     true,
			Weather: true,
			Wind:    true,
			Clouds:  true,
			Falls:   true,
			Stars:   true,
			Moon:    true,
		},
	}).OverRelief(a.relief)
	a.cameras = cameras.NewPlugin(a.world, cameras.Config{
		Turn:        true,
		Tilt:        true,
		Perspective: true,
		Grab:        true,
		Cell:        CameraCell,
		HeightUnit:  HeightUnit,
		Cage:        a.topography.Read(0),
		Walls:       a.buildings.Read(0),
		Levers:      []cameras.Lever{a.world.Detail(), a.light.Write(), a.atmosphere.Write()},
		Tactical:    cameras.Knobs{Strategy: cameras.InLayers, Layers: true},
		Riding:      cameras.Knobs{Strategy: cameras.InLayers, Layers: true},
		Arm: cameras.Arm{
			Pitch:    ArmPitch,
			Distance: ArmMetres / CameraCell,
			Aim:      1,
			Tilts:    true,
			Zooms:    true,
		},
	})
	a.tele = telemetry.NewPlugin(a.world).
		With(a.atmosphere.Read(0).Reporter(), a.light.Read(0).Reporter(),
			a.topography.Read(0).Reporter(), a.cameras.Read(0).Reporter())
	a.addresses = addresses.NewPlugin(a.world, mapped()).
		ShowStreets().
		ShowNumbers()
	a.players = players.NewPlugin(a.world, a.collision, a.cameras, a.board, a.selection,
		a.nav, a.driving, a.atmosphere, a.topography, a.light, a.roads, a.buildings,
		a.addresses)
	a.light.Write().AdaptShadows(true)
	a.atmosphere.Write().ShowClouds(atmosphere.AllBodies)
	a.atmosphere.CastClouds(atmosphere.CloudShadows{Ground: true, Figures: true, High: true})
}

// relief is the window's from the sea up to its heights, the low clouds' bands fitted to it
func (a *arena) relief() (low, peaks float32) {
	low, peaks = a.topography.Read(0).Span()
	return max(low, 0), peaks
}

func (a *arena) defineFigures() {
	a.board.Tiles(tiles()...)
	a.board.Surfaces(surface{})
	a.board.Figures(walker{})
	a.bridges.Figures(bridge{})
	a.tunnels.Figures(tunnel{})
	a.buildings.Figures(homes{})
	a.forest.Figures(greenery{light: a.light})
	a.atmosphere.Skies(earth{})
}

func (a *arena) definePlayer() error {
	a.player = a.players.Local("player")
	return a.player.Bind(a.players.Defaults()...)
}

// defineRules has no road laid through a building
func (a *arena) defineRules() {
	a.world.Roles().Define(BuilderRole, act.Branch[roads.Estimated]{
		Name: "a building in the way",
		When: cond.Self.If(roads.Over(buildings.Outline)),
		Then: act.Self.Do(roads.Refuse{Why: "a building stands in its way"}),
	})
	a.roads.Plays(a.world.Roles().Named(BuilderRole))
}

// highways are what the road tool lays, keys 1 to 9 and 0 in turn, the last three by the
// window
var highways = []string{ResidentialHighway, TertiaryHighway, SecondaryHighway, PrimaryHighway,
	TrunkHighway, ServiceHighway, TrackHighway, PedestrianHighway, roadsite.AsFootway,
	roadsite.AsSteps, roadsite.AsSquare, roadsite.AsParking, roadsite.AsCrossing}

// carried is how many of the highways, from the first, a bridge and a tunnel carry: the roads
// of the island's traffic
const carried = 6

// tariff prices a road: its metres by how wide its kind runs, five times that on a bridge and
// eight in a tunnel, a square and a car park by the ground they cover, and the earth its bed
// moves; what is razed for a fifth of that
func tariff(e roadsite.Estimate) float32 {
	perMetre := map[string]float32{ResidentialHighway: 12, TertiaryHighway: 14,
		SecondaryHighway: 16, PrimaryHighway: 20, TrunkHighway: 30, ServiceHighway: 6,
		TrackHighway: 3, PedestrianHighway: 8, roadsite.AsFootway: 2, roadsite.AsSteps: 4,
		roadsite.AsCrossing: 5}[e.Highway]
	switch {
	case e.Level > 0:
		perMetre *= 5
	case e.Level < 0:
		perMetre *= 8
	}
	price := e.Length*perMetre + e.Area/2 + (e.Cut+e.Fill)/10
	if e.Razes {
		return price / 5
	}
	return price
}

// bindKeys binds the game's own keys: Shift+N putting a walker under the cursor, 1 to 9 and 0
// choosing what the road tool lays, the first six what a bridge and a tunnel carry too
func (a *arena) bindKeys() error {
	keys := []control.Key{control.Key1, control.Key2, control.Key3, control.Key4, control.Key5,
		control.Key6, control.Key7, control.Key8, control.Key9, control.Key0}
	bindings := []control.Binding{control.Build(
		control.KeyPress{Key: control.KeyN, Mods: control.Mods{Shift: true}},
		"Put a walker under the cursor",
		a.walkerUnderCursor,
	)}
	for i, name := range highways[:len(keys)] {
		bindings = append(bindings, control.Give(control.KeyPress{Key: keys[i]},
			"Lay a "+name, roads.Kind{Name: name}).With(roads.Tool))
		if i >= carried {
			continue
		}
		for _, tool := range []control.Tool{roads.BridgeTool, roads.TunnelTool} {
			bindings = append(bindings, control.Give(control.KeyPress{Key: keys[i]},
				"Lay a "+name, roads.Kind{Name: name}).With(tool))
		}
	}
	return a.player.Bind(bindings...)
}

// walkerUnderCursor makes a walker of the player's where the cursor points, selected, on land
// nobody holds and no building stands on: no walled cell, no room, no solid of a house
func (a *arena) walkerUnderCursor(c control.Context) (world.Spawn, bool) {
	brd := a.board.Read(0).Board()
	at := c.World(c.Cursor)
	on, ok := brd.CellAt(at)
	if !ok {
		return world.Spawn{}, false
	}
	if k := brd.Kind(on); !k.Admits(cell.Land) || k.Solid {
		return world.Spawn{}, false
	}
	if m, ok := brd.Mapped(); ok && m.Walled(on) {
		return world.Spawn{}, false
	}
	built := brd.Built(on)
	for s := range uint8(cell.Storeys) {
		if built.Storey(s).Room() {
			return world.Spawn{}, false
		}
	}
	if !a.buildings.Read(0).Free(at.X, at.Y, a.world.Read(0).GroundAt(at)+walkerTall/2) {
		return world.Spawn{}, false
	}
	held := false
	a.board.Write().Occupancy().Holders(on,
		func(uid.UID64, cell.Domain, cell.Level) { held = true })
	if held {
		return world.Spawn{}, false
	}
	walker := kind.Named[unitRow](a.world.Kinds(), WalkerKind).Entry(unitRow{Start: on, At: at})
	return world.Spawn{Entry: walker.Told(
		players.Give{To: a.player.ID},
		selection.Allow{Selected: true},
	)}, true
}

func (a *arena) spawn() error {
	a.fresh = true
	level, err := a.board.Lay(boardFiles, "board.yaml")
	if err != nil {
		return err
	}
	if err := a.bridges.Write().Spawn(level); err != nil {
		return err
	}
	if err := a.tunnels.Write().Spawn(level); err != nil {
		return err
	}
	if err := a.buildings.Write().Spawn(level); err != nil {
		return err
	}
	if err := board.Spawn[fieldRow](level, nil); err != nil {
		return err
	}
	return board.Spawn[unitRow](level, board.Sides{
		PlayerSide: {players.Give{To: a.player.ID}, selection.Allow{}},
	})
}

func (a *arena) defineScenes() []game.Scene {
	main := &mainScene{arena: a}
	return []game.Scene{ui.NewScene(MainScene, main.screen()).
		Input(a.players.Handle).
		Issue(a.players.IssueAs(a.player))}
}

func (a *arena) update(ctx goke.RunCtx, d time.Duration) {
	a.buildings.RunPlan(ctx, d)
	a.bridges.RunPlan(ctx, d)
	a.tunnels.RunPlan(ctx, d)
	a.world.RunPlan(ctx, d)
	a.light.RunPlan(ctx, d)
	a.motion.RunPlan(ctx, d)
	a.collision.RunPlan(ctx, d)
	a.gravity.RunPlan(ctx, d)
	a.board.RunPlan(ctx, d)
	a.forest.RunPlan(ctx, d)
	a.interiors.RunPlan(ctx, d)
	a.nav.RunPlan(ctx, d)
	a.driving.RunPlan(ctx, d)
	a.atmosphere.RunPlan(ctx, d)
	a.selection.RunPlan(ctx, d)
	a.topography.RunPlan(ctx, d)
	a.roads.RunPlan(ctx, d)
	a.addresses.RunPlan(ctx, d)
	a.cameras.RunPlan(ctx, d)
	a.players.RunPlan(ctx, d)
	ctx.Sync()
}
