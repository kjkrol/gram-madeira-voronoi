package main

import (
	"bytes"
	"embed"
	"image"
	"image/jpeg"
	"log"

	"github.com/kjkrol/gram/plugins/topography/painter"
)

// Poly Haven's, CC0, each 512 px of a 1k diffuse: the grasses, the gravel and the close ones
// gram-madeira-square's (grass-meadow, withered-grass, road-gravel; grass-ground, grass-leafy,
// grass-sparse, road-stones), the asphalt asphalt_02, the pavements' stones cobblestone_pavement
// and a square's paving cobblestone_square.
//
//go:embed textures/*.jpg
var textures embed.FS

// photo.jpg is the window seen from above, its top-left corner the level's north-west one, a
// pixel Sentinel-2's 10 m: clear summer days of 2025 put together (gramap's
// photo/photograph.py). Contains modified Copernicus Sentinel data 2025.
//
//go:embed photo.jpg
var photo []byte

// how many metres a side each photograph covers in life: the grass and the gravel some 2.5 m of
// ground, 3 m of asphalt, 2.5 m of pavement, a metre of a square's cobbles (Poly Haven's)
const (
	grassSide    = 2.5
	gravelSide   = 2.5
	asphaltSide  = 3
	pavementSide = 2.5
	cobblesSide  = 1
	// a close photograph's, taken standing: two metres of the ground at one's feet
	closeSide = 2
)

// details is the texture over each kind's ground: the middle tier, the grass a mosaic of greener
// and drier, one photograph a kind elsewhere; close at one's feet the grass's and the track's
func details() map[string]painter.Detail {
	grass := detail(grassSide, "grass-meadow", "withered-grass")
	grass.Middle.Mottle = grassMottle
	grass.Close = tier(closeSide, "grass-ground", "grass-leafy", "grass-sparse")
	track := detail(gravelSide, "road-gravel")
	track.Close = tier(closeSide, "road-stones")
	asphalt := detail(asphaltSide, "road-asphalt")
	pavement := detail(pavementSide, "pavement-stones")
	cobbles := detail(cobblesSide, "square-cobbles")
	return map[string]painter.Detail{
		EarthCell:      grass,
		VergeCell:      grass,
		IslandCell:     grass,
		BankCell:       grass,
		SeparatorCell:  grass,
		IsletCell:      grass,
		GreenCell:      grass,
		LaneCell:       asphalt,
		MiddleCell:     asphalt,
		SectorCell:     asphalt,
		CarParkCell:    asphalt,
		PavementCell:   pavement,
		YardCell:       pavement,
		FootwayCell:    pavement,
		StepsCell:      pavement,
		SquareCell:     cobbles,
		PedestrianCell: cobbles,
		TrackCell:      track,
	}
}

// how much of each of its photographs' own colour the grass keeps from afar, where each lies
const grassMottle = 0.6

// detail is the photographs named, each covering side metres of life, the middle tier
func detail(side float32, names ...string) painter.Detail {
	return painter.Detail{Middle: tier(side, names...)}
}

// tier is the photographs named, each covering side metres of life
func tier(side float32, names ...string) painter.Tier {
	t := painter.Tier{Side: side}
	for _, name := range names {
		t.Tiles = append(t.Tiles, painter.Tile{Image: texture(name)})
	}
	return t
}

func texture(name string) image.Image {
	f, err := textures.Open("textures/" + name + ".jpg")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		log.Fatalf("textures/%s.jpg: %v", name, err)
	}
	return img
}

// photograph is the window seen from above
func photograph() image.Image {
	img, err := jpeg.Decode(bytes.NewReader(photo))
	if err != nil {
		log.Fatalf("photo.jpg: %v", err)
	}
	return img
}
