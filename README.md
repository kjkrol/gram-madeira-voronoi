# gram-madeira-voronoi

Madeira on the mosaic board: a demo of the [gram](https://github.com/kjkrol/gram) engine on a
ground laid as a mosaic of cells round points ([mosaic](https://github.com/kjkrol/mosaic), a
Voronoi diagram), its roads OpenStreetMap's own lines laid as the board's cells. Today it is
Funchal, 2 km round its old town; the island comes later.

| Demo | What it shows |
|---|---|
| [`funchal`](funchal) | Funchal, 2160 m a side, on the mosaic's board over the town's own hills: each lane one cell from junction to junction, a junction's middle one, a roundabout's sectors round its island, the pavements by the kerb, the separators between carriageways, the squares and the pedestrian streets in the game's colours (the mosaic's look has six kinds: a separator and an island are drawn as a verge, a square and a pedestrian street as a pavement, a roundabout's sectors as a junction's middle); a camera flying over it, the ground laid in full part by part of 512 m where it looks closely, the roads ribbons far off |

```bash
make funchal
```

W, S, A, D and the cursor at an edge fly the camera, the wheel, = and - draw it in and out, Q
and E turn it, R and F tilt it, Tab looks in perspective; K shows the controls, F10 the
settings, ~ the telemetry.

## What it is not yet

- No units and no navigation over the board's cells; no buildings; no water: the sea is ground
  at 0 m.
- No levels: a road on a bridge or in a tunnel is left out, its stretch missing from the board.
- The roads lie on the ground as the heights have it: no profile is solved for them.
- Pavements only by the kerb, as a road's class and tags say: OpenStreetMap's own pavements,
  crossings, steps and car parks are not laid yet, so the map keeps none of them.
- The edges of the excerpt fall to 0 m within their last cell (gramap keeps a map's edges at
  the sea's level), so the town stands on a block with cliffs on its landward sides.

## The map

The demo is laid by its level, `funchal/geography`: the excerpt in tiles of 512 m, each with
the ground's heights as an image, OpenStreetMap's lines as GeoJSON and the board's points
(`board.bin`), laid once by [gramap](https://github.com/kjkrol/gramap) with gram's own rules,
so the engine reads the board and works none of it out (3.7 MB; the board 2.8 MB of it). The
recipe is `funchal.yaml`: where, the cells, the classes of road kept and how wide each lies.

```bash
make map
```

makes the level anew from `sources/`, which keeps what the level was made of, so nothing is
fetched: OpenStreetMap's answer to the query gramap asks for this recipe (the answers fetched
on 2026-11-16 and 2026-11-22, cut to the query's classes, kinds and box) and the four Terrain
Tiles at zoom 14 the heights are read from (about 8 m a pixel).

## Building

The board is not in a tagged gram yet: the module builds through a Go workspace joining it with
gram (and its mosaic, goke, ceremony, aabbworld and hpastar) and, for `make map`, gramap. The
Makefile runs with `GOEXPERIMENT=simd`, as gram's does.

# Credits

- The roads, pedestrian streets and squares: ©
  [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors, under the Open Database
  License.
- The heights: the Terrain Tiles on AWS, Mapzen's Tilezen terrarium — SRTM, EU-DEM
  (Copernicus), GMTED2010, ETOPO1 and others; see their
  [attribution](https://github.com/tilezen/joerd/blob/master/docs/attribution.md).

# License

[MIT](LICENSE)
