package main

import (
	"embed"
	"io/fs"
	"time"

	"github.com/kjkrol/goke/v3"
	"github.com/kjkrol/gram"
	"github.com/kjkrol/gram/game"
	"github.com/kjkrol/gram/game/stage"
	"github.com/kjkrol/gram/lod"
	"github.com/kjkrol/gram/plugins/cameras"
	"github.com/kjkrol/gram/plugins/light"
	"github.com/kjkrol/gram/plugins/mosaic"
	"github.com/kjkrol/gram/plugins/players"
	"github.com/kjkrol/gram/plugins/telemetry"
	"github.com/kjkrol/gram/plugins/world"
	"github.com/kjkrol/gram/ui"
)

const (
	TPS          = 60
	ScreenWidth  = 1280
	ScreenHeight = 800
	// metres a side, a world unit a metre: the level's own
	WorldSide = 2160
	// screen pixels a metre: the board laid in full under the camera
	StartZoom = 4
	// a sector's side in the space's buckets, 64 m each
	SectorBuckets = 2
	// a cell of the map drawn as a 64 x 32 diamond, a metre of height lifting a point as far as
	// a metre of ground spans there: the hills as steep as they are
	CellSize   = 16
	HeightUnit = 2.45
)

//go:embed geography
var geography embed.FS

type arena struct {
	world     *world.Plugin
	light     *light.Plugin
	ground    *mosaic.Plugin
	cameras   *cameras.Plugin
	telemetry *telemetry.Plugin
	players   *players.Plugin

	player *players.Player
}

func main() {
	props := game.Props{
		Title: "Funchal on the mosaic",
		Description: "Funchal, 2 km round its old town, on the mosaic's board: OpenStreetMap's " +
			"roads laid as cells of a ground of points, over the town's own hills. Each lane " +
			"is one cell from junction to junction, a junction's middle one, a roundabout's " +
			"sectors round its island, the pavements by the kerb, the separators between " +
			"carriageways, the squares and the pedestrian streets. W, S, A, D and the cursor " +
			"at an edge fly the camera, the wheel, = and - draw it in and out, Q and E turn " +
			"it, R and F tilt it, Tab looks in perspective; drawn in, the ground under the " +
			"camera is laid in full, part by part of 512 m, drawn out the roads are ribbons. " +
			"~ shows the telemetry, K the controls.",
		ScreenWidth: ScreenWidth, ScreenHeight: ScreenHeight, Resizable: true,
		TargetTPS: TPS,
	}
	a := &arena{}
	funchal := stage.New(FunchalStage).
		World(world.Config{
			Space:    world.SpaceCfg{Width: WorldSide, Height: WorldSide},
			Entities: world.EntitiesCfg{MaxCount: 1024, MinSize: 1, MaxSize: 16},
			Sectors:  world.SectorsCfg{Buckets: SectorBuckets},
			LOD: lod.Ladder{
				// a metre in 6 pixels is the standard scale exact, in 2.5 the board still laid
				// in full, under 0.6 the roads ribbons
				Scales: [lod.Levels - 1]float32{0, 0, 6, 2.5, 0.6, 0},
			},
			Heights: true,
		}).
		Plugins(a.makePlugins).
		Players(a.definePlayer).
		Scenes(a.defineScenes).
		Shows(MainScene, telemetry.SceneName).
		Update(a.update)
	gram.Run(game.New(props, funchal))
}

func (a *arena) makePlugins(w *world.Plugin) {
	a.world = w
	level, err := fs.Sub(geography, "geography")
	if err != nil {
		panic(err)
	}
	land, err := mosaic.Load(level, "level.yaml")
	if err != nil {
		panic(err)
	}
	a.light = light.NewPlugin(a.world, light.Config{})
	a.ground = mosaic.NewPlugin(a.world, land, mosaic.Config{})
	a.cameras = cameras.NewPlugin(a.world, cameras.Config{
		Turn:        true,
		Tilt:        true,
		Perspective: true,
		Cell:        CellSize,
		HeightUnit:  HeightUnit,
		Cage:        a.ground.Read(0),
	})
	a.telemetry = telemetry.NewPlugin(a.world).With(a.ground.Read(0).Reporter())
	a.players = players.NewPlugin(a.world, a.cameras, a.light)
}

func (a *arena) definePlayer() error {
	a.player = a.players.Local("player")
	return a.player.Bind(a.players.Defaults()...)
}

func (a *arena) defineScenes() []game.Scene {
	main := &mainScene{arena: a}
	return []game.Scene{ui.NewScene(MainScene, main.screen()).
		Input(a.players.Handle).
		Issue(a.players.IssueAs(a.player))}
}

func (a *arena) update(ctx goke.RunCtx, d time.Duration) {
	a.world.RunPlan(ctx, d)
	a.light.RunPlan(ctx, d)
	a.ground.RunPlan(ctx, d)
	a.cameras.RunPlan(ctx, d)
	a.players.RunPlan(ctx, d)
	ctx.Sync()
}
