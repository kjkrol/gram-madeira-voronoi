package main

import (
	"cmp"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/kjkrol/gram/model"
	"github.com/kjkrol/gram/plugins/board/grid"
	"github.com/kjkrol/gram/plugins/board/mapfile"
	"github.com/kjkrol/gram/plugins/mosaic"
	"github.com/kjkrol/gram/plugins/mosaic/site"
)

// the window's level in files (make window), and the board laid over its cells
var (
	//go:embed level
	levelFiles embed.FS
	//go:embed board.yaml
	boardFiles embed.FS
)

// levelDir is where the level lies baked: in the user's cache, in a folder named after what
// the level holds and the rules its roads are baked by
func levelDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	sum := sha256.New()
	sum.Write([]byte{mosaic.BandsRules, site.Rules})
	files, err := levelFiles.ReadDir("level")
	if err != nil {
		return "", err
	}
	for _, f := range files {
		data, err := levelFiles.ReadFile("level/" + f.Name())
		if err != nil {
			return "", err
		}
		sum.Write([]byte(f.Name()))
		sum.Write(data)
	}
	names := []string{PierModel, RailModel}
	for _, h := range houses {
		names = append(names, h.model)
	}
	for _, name := range names {
		data, err := modelFiles.ReadFile("models/" + name + ".glb")
		if err != nil {
			return "", err
		}
		sum.Write(data)
	}
	fmt.Fprint(sum, pierEnds, spans, concreteSurface, steelSurface, "covers told", bankWall, paving())
	name := "madeira-" + hex.EncodeToString(sum.Sum(nil)[:6])
	return filepath.Join(cache, "gram-madeira-voronoi", name), nil
}

// bakedBy is how the level's ground is baked: its roads from afar too, its bridges on today's
// concrete piers between steel guardrails, its houses of models a cell a room, the ground round
// its buildings the slope as it lies, each on a floor of its own, a road's bank higher than
// bankWall a concrete wall, its ground at zero within no coastline the sea. The roads built
// and razed while the game runs bake what they reach alike.
func bakedBy() mosaic.Baking {
	return mosaic.Baking{
		Far:  FarApart,
		Afar: func(string) bool { return true },
		// no cover of the land told yet, and the sea laid as the sea all the same
		Cover:     func(mapfile.Cell) uint8 { return 0 },
		Pier:      mesh(PierModel),
		Rail:      mesh(RailModel),
		PierEnds:  pierEnds,
		Span:      span,
		Structure: concreteSurface,
		Railing:   steelSurface,
		Models:    housesBaked(),
		BankWall:  bankWall,
		Paving:    paving(),
	}
}

// yardCover is the cover the town's paved ground lies under: board.yaml's yard
const yardCover = 1

// paving is how the town's open ground is paved: a block its buildings cover over half of from
// wall to wall, the old town's, a block they cover two fifths of between its houses' fronts
// and their streets.
func paving() mosaic.Paving {
	return mosaic.Paving{
		Whole:  0.55,
		Fronts: 0.4,
		Cover:  yardCover,
	}
}

// housesBaked are the models the houses of the map tagged as one stand as, their rooms a cell
// each of the level
func housesBaked() map[string]model.Mesh {
	out := make(map[string]model.Mesh, len(houses))
	for _, h := range houses {
		out[h.tag] = mesh(h.model)
	}
	return out
}

// how high a road's bank stands at the most, metres: a higher one is a concrete wall, as the
// island's roads are carried
const bankWall = 2

// the surfaces a bridge's piers and its guardrails are drawn as, past the level's own: the
// numbers board.yaml's surfaces name concrete and steel
const (
	concreteSurface mosaic.Kind = 20
	steelSurface    mosaic.Kind = 21
)

// the pier's footing, 0.8 m, and its cap, 1.6 m, keep their height, its columns drawn out
var pierEnds = [2]float32{0.8, 1.6}

// spans is how far apart a bridge's piers stand by its road's highway, metres: the VR1's
// viaducts 40 m, a primary road's 30, a street's or a lane's 15
var spans = map[string]float32{"trunk": 40, "trunk_link": 40, "primary": 30,
	"primary_link": 30}

const streetSpan = 15

func span(highway string) float32 {
	if s, ok := spans[highway]; ok {
		return s
	}
	return streetSpan
}

// cells are the level's cells, read from where it lies baked by this gram's rules
func cells(dir string) (grid.Mapped, error) {
	level, err := mapfile.Load(os.DirFS(dir), "level.yaml")
	if err != nil {
		return nil, err
	}
	if _, ok, err := level.GroundKept(); err != nil || !ok {
		return nil, cmp.Or(err, errors.New("its tiles keep no ground"))
	}
	return grid.DefaultGrids{}.Mosaic(level, site.Rules)
}

// bake has the level lie baked where the game reads it, unless it lies there already: cut into
// tiles, its board laid and kept in them, its ground baked with its roads from afar too
func bake() error {
	dir, err := levelDir()
	if err != nil {
		return err
	}
	if _, err := cells(dir); err == nil {
		return nil
	}
	start := time.Now()
	baking := dir + ".baking"
	if err := os.RemoveAll(baking); err != nil {
		return err
	}
	err = mosaic.Cut(levelFiles, "level/level.yaml", baking, mosaic.Cutting{Tile: TileSide})
	if err != nil {
		return err
	}
	worked, err := mosaic.Load(os.DirFS(baking), "level.yaml")
	if err != nil {
		return err
	}
	board := worked.Lay(WorldWidth, WorldHeight)
	if err := mapfile.CutBoard(baking, "level.yaml", board.Kept()); err != nil {
		return err
	}
	laid, err := mosaic.Load(os.DirFS(baking), "level.yaml")
	if err != nil {
		return err
	}
	err = mosaic.Bake(laid, worked.Roads, WorldWidth, WorldHeight, baking, "level.yaml",
		bakedBy())
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.Rename(baking, dir); err != nil {
		return err
	}
	log.Printf("the level baked into %s in %v", dir, time.Since(start).Round(time.Second))
	return nil
}
