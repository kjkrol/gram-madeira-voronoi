# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this
repository.

## What this is

**gram-madeira-voronoi** (module `github.com/kjkrol/gram-madeira-voronoi`) is Madeira on the
mosaic board of the [gram](https://github.com/kjkrol/gram) engine (the level's cells round
points over the library [mosaic](https://github.com/kjkrol/mosaic), its roads lying on the
ground as bands of their own, as gram's `examples/board/streets` lays them), for now over a
window of the island: Funchal from the harbour up to the VR1.

- `madeira/` — the game, written as gram's `examples/board/streets` is (`demo.go` the Stage,
  `scene.go` how it looks, `names.go` its names, `level.go` its bake, `tiles.go` the kinds of
  its cells, a figure a file, `board.yaml` the map's kinds laid as them and the walkers) over
  its level in files, `level/`, which it embeds and bakes into the user's cache (`make level`).
- `cmd/window` — cuts a window out of the island's map in tiles, `madeira/geography`, into
  `madeira/level` (`make window`). The island's map is gramap's (`make map`), kept out of git:
  too large.
- `madeira.yaml` — the recipe of the island's map, gramap's to read: the game's content (the
  frame, the classes kept, how wide each lies, the tiles).
- `sources/` — what the map is made of, in gramap's cache layout: OpenStreetMap's answer
  (the proof's, cut to the recipe's query), the Terrain Tiles and the land cover.

gram lives beside it (`/home/karol/CODE/gram`; mosaic `/home/karol/CODE/mosaic`, gramap
`/home/karol/CODE/gramap`): **the rules of the house, the skills of the engine's layers and the
way a demo is written are gram's** (`gram/CLAUDE.md`, `gram/.claude/skills`: `gram-game`,
`gram-plugins`' mosaic, `gram-probe`), read there and never repeated here.

## Commands

```bash
go build -o bin/ ./... && go vet ./... && gofmt -l . && go test ./...  # the verification sequence
make madeira                                     # the game, its level baked first
make window                                      # the window cut anew (CENTRE, SIZE)
make map                                         # the island's map anew, by gramap
```

`go.mod` names gram's tags: the module builds with `GOWORK=off` against them, and through
`/home/karol/CODE/go.work` against the local clones; `make map` needs gramap in a workspace. The
Makefile runs with `GOEXPERIMENT=simd`. The game is a GUI program: it is checked by a shot
(`GRAM_SHOT`) or a probe in a copy of `madeira/` (gram's `gram-probe`; never copy
`madeira/geography`, 1.1 GB).

## What to know

- A window's level is baked by the game's own `-bake` (`make level`), into a cache folder named
  by its files and gram's rules, so a change to either is baked anew. The island's map in
  tiles (`madeira/geography`) is gramap's old level, roads laid as cells: a window takes only
  its heights, the sea's depths and OpenStreetMap's features from it. Written anew it takes
  gramap some 80 minutes and 8 GB of memory with `GOMAXPROCS=6 GOMEMLIMIT=9GiB`.
- Nothing is fetched: `make map` reads `sources/`, `make window` the island's map. A recipe
  asking anything else of OpenStreetMap is another query and its answer would be fetched; take
  it from data already on disk where there is any.
- Nothing of the Region's 2 m terrain model enters this repository: its licence is not clear.
- Commits, pull requests, docs and comments follow gram's rules; the user tags and merges.
