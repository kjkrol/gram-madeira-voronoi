# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this
repository.

## What this is

**gram-madeira-voronoi** (module `github.com/kjkrol/gram-madeira-voronoi`) is Madeira on the
mosaic board of the [gram](https://github.com/kjkrol/gram) engine (`plugins/mosaic`, over the
library [mosaic](https://github.com/kjkrol/mosaic)), the last stage of the mosaic board
programme; today Funchal's 2 km excerpt, the island to come.

- `funchal/` — the demo (`demo.go` the Stage, `scene.go` how it looks, `names.go` its names)
  and its level, `geography/`, in tiles with the board laid in them; `geography.yaml` beside it
  is the level a square board would lay, which gramap writes too and the mosaic does not read.
- `funchal.yaml` — the recipe of the level, gramap's to read: the game's content (the frame,
  the classes kept, how wide each lies, the tiles).
- `sources/` — what the level was made of, in gramap's cache layout: OpenStreetMap's answer
  (the proof's, cut to the recipe's query) and the Terrain Tiles.

gram lives beside it (`/home/karol/CODE/gram`; mosaic `/home/karol/CODE/mosaic`, gramap
`/home/karol/CODE/gramap`): **the rules of the house, the skills of the engine's layers and the
way a demo is written are gram's** (`gram/CLAUDE.md`, `gram/.claude/skills`: `gram-game`,
`gram-plugins`' mosaic, `gram-probe`), read there and never repeated here.

## Commands

```bash
go build -o bin/ ./... && go vet ./... && gofmt -l . && go test ./...  # the verification sequence
make funchal                                                          # the demo
make map                                                              # the level anew, by gramap
```

`go.mod` names gram v0.27.0, which has no board: until a tag of gram has it, the module builds
through a `go.work` joining gram (on the board's branch), mosaic, goke, ceremony, aabbworld,
hpastar and this repository, and `make map` needs gramap (on its board's branch) in it too. The
Makefile runs with `GOEXPERIMENT=simd`. The demo is a GUI program: it is checked by a shot
(`GRAM_SHOT`) or gram's `gram-probe` scripts pointed here (`PROBE_DEMOS`, the demo dir
`funchal`).

## What to know

- The board is gramap's, never the engine's: a change to the recipe, to gram's board rules
  (`mosaic/site.Rules`, which the level's manifest carries) or to gramap is followed by
  `make map`; a level of other rules is refused when the demo loads.
- Nothing is fetched: `make map` reads `sources/`. A recipe asking anything else of
  OpenStreetMap is another query and its answer would be fetched; take it from data already
  on disk where there is any.
- Nothing of the Region's 2 m terrain model enters this repository: its licence is not clear.
- Commits, pull requests, docs and comments follow gram's rules; the user tags and merges.
