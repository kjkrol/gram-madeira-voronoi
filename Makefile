GO = go

# every build, test and run with the simd experiment, as gram's own Makefile has it: aabbworld's
# pair sweep eight boxes at a time on a CPU with AVX2; GOEXPERIMENT= on the command line goes
# without it
GOEXPERIMENT ?= simd
export GOEXPERIMENT

# the map maker, a tool of its own, joined by a Go workspace (go.work)
GRAMAP ?= github.com/kjkrol/gramap

# the island's map in tiles, which a window is cut from
ISLAND = madeira/geography

# the window cut: its middle, metres east of the island's west edge and south of its north
# edge, and its size; Funchal from the harbour up to the VR1 unless said otherwise
CENTRE ?= 39168,30336
SIZE ?= 2048,2560

.PHONY: all madeira level window map build test clean

all: build

## madeira: the game over the window, its level baked first where it is not
madeira: level
	$(GO) run ./madeira

## level: bakes the window's level into the user's cache where it does not lie baked by these
## rules: cut into tiles, its board laid, its ground's meshes with its roads as bands
level:
	$(GO) run ./madeira -bake

## window: cuts the window out of the island's map into madeira/level, the level in files the
## game embeds (make level bakes it anew after)
window: $(ISLAND)/level.yaml
	$(GO) run ./cmd/window -from $(ISLAND) -to madeira/level -centre $(CENTRE) -size $(SIZE)

$(ISLAND)/level.yaml:
	$(MAKE) map

## map: the island's map in tiles made anew by gramap from the recipe and what sources/ keeps
## of OpenStreetMap, the Terrain Tiles and the land cover: nothing is fetched
map:
	$(GO) run $(GRAMAP) -recipe madeira.yaml -geography $(ISLAND) -cache sources/terrarium

## build: every package built, the game and the window's cutter into bin/
build:
	$(GO) build -o bin/ ./...

test:
	$(GO) test ./...

clean:
	$(GO) clean
