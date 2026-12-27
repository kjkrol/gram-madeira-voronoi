# gram-madeira-voronoi

Madeira on the mosaic board: a game on the [gram](https://github.com/kjkrol/gram) engine over a
ground laid as a mosaic of cells round points ([mosaic](https://github.com/kjkrol/mosaic), a
Voronoi diagram), its roads OpenStreetMap's own lines lying on it as bands of their own. For now
a window of the island: Funchal from the harbour up to the VR1, 2048 by 2560 m.

| Game | What it shows |
|---|---|
| [`madeira`](madeira) | Funchal's streets with their pavements, kerbs and crossings, its pedestrian streets and squares, its steps, car parks and roundabouts, and the VR1's two carriageways with their lanes and slip roads, an expressway's asphalt from edge to edge with no kerb and no pavement, over the ribeiras on their viaducts, today's concrete piers under them 40 m apart and steel guardrails on concrete kerbs along them, and through the hills in their lit tunnels, each road as wide as its kind and its lanes say, on its bank over the island's own relief; the sea in the harbour turning to its shallows, the streams in their water; the town's 6 762 buildings of OpenStreetMap standing on their outlines at life's size, each laid as the rectangles of its own area on its walls' axes, as many storeys high as the map tells or as the map's own buildings of its size have, lime-rendered and washed white and pale under terracotta roofs, framed in basalt, the modern blocks flat-roofed, each with a door facing its street, a thousand of them the square game's house models made in Blender where one fits the outline by its size and storeys, at its own metres, its ground floor walked into room by room; the streets' names written along them and the houses' numbers over their doors, each an option on F10, and before a camera riding a walker the address he stands at, under the weather's bar, in the names' place; the grass, the asphalt, the pavements' stones and the squares' cobbles in photographs; the Earth's sky over it, the day going by with the sun and the moon, Madeira's weather changing and the clouds' shadows going over; people as big as in life, gram-madeira-square's walkers, six about the old town, sent along the pavements and across the crossings, over the viaducts and through the tunnels |

```bash
make madeira
```

`make madeira` bakes the window's level first where it does not lie baked (`make level`, about
two minutes, into the user's cache, `gram-madeira-voronoi/madeira-<hash>`), then runs the game.

The game opens from above over the square of the Sé, in the old town.
A click selects a walker, a drag every walker in its box, and a right click sends the selected
there, along the pavements and across the crossings; C follows one and V rides him, behind and
then inside, WSAD walking him. The cursor at an edge scrolls the camera, in a corner turns it,
a right drag with nobody selected moves the map, = and - draw it in and out. Shift+R takes a road
in hand (1 to 0 or the window choose its kind, its ends clicked, then the points it bends
through, OK builds it), Shift+B a bridge, Shift+T a tunnel, Shift+X razes; Shift+N puts a
walker of the player's under the cursor, selected, on land nobody holds outside the buildings;
K shows the keys, F10 the settings, ~ the telemetry, F5 saves and F9 loads.

## What it is not yet

- A bridge shorter than the ground's cell under it, both its heads over another road, is drawn
  and walked by nobody (one in this window, way/272879169).
- No lamps, no coast drawn as such, the land cover's kinds not laid: no park is told from any
  other open ground, and the trees stand on all of it alike. A building on its outline is
  shut, nobody walks into it yet, and one with a courtyard, one longer than 60 m or one a
  road cuts too far into is rectangles still. The ground takes one photograph a kind, laid
  wider far off (a square's cobbles a few metres across from the hills), and no photograph of
  the place.
- A walker sent into a block's ground may stand at its edge.

## The window and the map

The game embeds its level in files, `madeira/level` (its manifest, its heights, the sea's
depths and OpenStreetMap's features in metres), cut out of the island's map by `make window`
(`cmd/window`; `CENTRE` and `SIZE` name another window, in metres east of the island's west edge
and south of its north edge), its buildings from OpenStreetMap's answer kept in
`sources/osm/funchal-buildings.json` (asked once of the Overpass API's French mirror on
2026-12-21, the tags the game reads kept), its streets' names from `funchal-ways.json` and its
houses' numbers from `funchal-addresses.json` beside it (asked on 2026-12-24; `-ways`,
`-addresses`), with the footpaths the island's map leaves out. A building's door is the map's
entrance where it tells one, else it stands in a wall with something walked before its sill (a
pavement, a footway, a pedestrian street, a square, a street's own carriageway where it has no
pavement), never facing a bridge's deck or an expressway; a door standing back from all of
these has a path laid from its sill to the nearest of them, a pavement's line of the level,
one a building: a wing behind takes a door only where it opens onto something walked itself.
A rectangle under 2 m wide stands nowhere, one under 3 m not beside a wider of its building,
and a building under 3 m wide is a shed. Buildings whose outlines share a wall stand in a row:
those whose walls lie within 15° of each other are laid one way, and the walls two of them
face each other with are put on one line.
A building of no rectangle and of one wing stands on its own outline (`building=tenement`,
or `slab` under a flat roof), cut off every carriageway and pavement it would lie on, its
doors the entrances on its walls: its walls are bays of models made in Blender
(`madeira/models/kit.py`: a storey's window, the ground's, a door's; a modern block's with a
balcony, a shop front and a glazed door), as many a wall as fit its length, under a hipped
roof of tiles or a flat one behind a parapet. `make window` counts those on their outlines
and those left as rectangles, with why.
The town's trees and flowers are the game's own kinds (`madeira/trees.go`), in metres:
jacarandas, planes and palms on the lawn along the pavements and on the roads' green, none
on a pavement, laurels, bananas, palms, dragon trees and araucarias over bougainvilleas,
hydrangeas and strelitzias on the open ground, each a body of a few parts, off every wall
and kerb and above the sea.
The town's landmarks stand as models of their own: the cathedral (Sé) and the three forts,
Fortaleza do Pico, Fortaleza de São Lourenço with its palace and Fortaleza de São Tiago, each
made in Blender on the map's outline of it (`madeira/models/landmarks.py`; the outlines in
`sources/osm/funchal-landmarks.json`, asked of the Overpass API on 2026-12-24; `-landmarks`).
The ground under a landmark is one, laid whole on its outline off the ways, by which nothing
else stands (`building=landmark`), or in the rectangles fitted to the outline where the ways
leave too little of it whole (Pico); its model stands
by a line of `madeira/board.yaml`, on the middle of its outline's box turned as its walls run,
both logged by `make window`. One is seen from outside: nobody walks into it yet.
The island's map, `madeira/geography`, is the map in tiles
[gramap](https://github.com/kjkrol/gramap) writes from the recipe `madeira.yaml` and `sources/`
(`make map`, gramap joined by a Go workspace; nothing is fetched): it is kept out of git, too
large. A window's level is baked by the game itself (`make level`) by gram's own rules, its
board laid, its ground's meshes and its roads as bands, so the game works none of it out as it
runs.

The module builds against gram v0.36.0 (`GOWORK=off`), and against a local gram where a Go
workspace joins one.
The Makefile runs with `GOEXPERIMENT=simd`, as gram's does.

# Credits

- The roads, pavements, pedestrian streets, squares, crossings, steps and car parks: ©
  [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors, under the Open Database
  License.
- The heights: the Terrain Tiles on AWS, Mapzen's Tilezen terrarium — SRTM, EU-DEM
  (Copernicus), GMTED2010, ETOPO1 and others; see their
  [attribution](https://github.com/tilezen/joerd/blob/master/docs/attribution.md).
- The ground's photographs: Poly Haven, CC0 (the grasses, the gravel and the close ones
  gram-madeira-square's).
- The window seen from above (`madeira/photo.jpg`): contains modified Copernicus Sentinel data
  2025, clear summer days of Sentinel-2 put together by gramap's `photo/photograph.py`.
- The walkers' model: gram-madeira-square's, made in Blender; the bridges' piers and guardrails
  the game's own (`madeira/models/make.py`), and so are the cathedral and the forts
  (`madeira/models/landmarks.py`), made on OpenStreetMap's outlines of them, and the bays of
  the buildings' walls (`madeira/models/kit.py`).
- The land cover (the island's map): CORINE Land Cover 2018, © European Union, Copernicus Land
  Monitoring Service, European Environment Agency (EEA); the Natura 2000 sites, © EEA.

# License

[MIT](LICENSE)
