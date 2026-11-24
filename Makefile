GO = go

# every build, test and run with the simd experiment, as gram's own Makefile has it: aabbworld's
# pair sweep eight boxes at a time on a CPU with AVX2; GOEXPERIMENT= on the command line goes
# without it
GOEXPERIMENT ?= simd
export GOEXPERIMENT

# the map maker, a tool of its own: the workspace's (go.work) until a tag of it lays the board,
# then github.com/kjkrol/gramap@<that tag>
GRAMAP ?= github.com/kjkrol/gramap

.PHONY: all funchal map build test clean

all: build

## funchal: Funchal's 2 km on the mosaic board, a camera over it
funchal:
	$(GO) run ./funchal

## map: the level made anew from the recipe (funchal/geography and funchal/geography.yaml),
## from what sources/ keeps of OpenStreetMap and the Terrain Tiles: nothing is fetched
map:
	$(GO) run $(GRAMAP) -recipe funchal.yaml -geography funchal/geography \
		-cache sources/terrarium

## build: every package built, the demos into bin/
build:
	$(GO) build -o bin/ ./...

test:
	$(GO) test ./...

clean:
	$(GO) clean
