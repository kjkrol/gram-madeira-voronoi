package main

const (
	MadeiraStage = "madeira"
	MainScene    = "main"
)

const (
	WalkerKind = "walker"
	BridgeKind = "bridge"
	TunnelKind = "tunnel"
	// the town's buildings: a house under a hipped roof or a gabled one, a block under a flat
	// roof, a shed of one storey
	HippedKind = "hipped house"
	GabledKind = "gabled house"
	FlatKind   = "flat block"
	ShedKind   = "shed"
	// the buildings standing on their own outlines where those are no rectangles, their walls
	// bays of models set along them: a tenement under tiles, a slab under a flat roof
	TenementKind = "tenement"
	SlabKind     = "slab"
	// the town's trees and flowers, and the fields they are planted over: the roads' green
	// and the open ground
	JacarandaKind     = "jacaranda"
	PlaneKind         = "plane"
	LaurelKind        = "laurel"
	PalmKind          = "palm"
	DragonKind        = "dragon tree"
	AraucariaKind     = "araucaria"
	BananaKind        = "banana"
	BougainvilleaKind = "bougainvillea"
	HydrangeaKind     = "hydrangea"
	StrelitziaKind    = "strelitzia"
	AvenueKind        = "avenue trees"
	StreetGreenKind   = "street green"
	GardensKind       = "gardens"
	// the houses standing as gram-madeira-square's models made in Blender where one fits its
	// outline: a cottage, a fisherman's, one with a porch, a house of two storeys, a shop, a
	// manor, a town house, a block of three storeys, a modern house and a block of flats
	ElementarKind = "elementar"
	PescadorKind  = "pescador"
	AlpendreKind  = "alpendre"
	SobradoKind   = "sobrado"
	VendaKind     = "venda"
	QuintaKind    = "quinta"
	MoradiaKind   = "moradia"
	PredioKind    = "predio"
	ModernaKind   = "moderna"
	BlocoKind     = "bloco"
	// Funchal's landmarks, each a model made on the map's outline of it (models/landmarks.py):
	// the cathedral, the fort on the hill, the fort with the palace in it, the fort on the shore
	SeKind       = "sé"
	PicoKind     = "fortaleza do pico"
	LourencoKind = "fortaleza de são lourenço"
	TiagoKind    = "fortaleza de são tiago"
)

// what the level's map tags each kind of building (cmd/window)
const (
	HippedTag = "hipped"
	GabledTag = "gabled"
	FlatTag   = "flat"
	ShedTag   = "shed"

	ElementarTag = "elementar"
	PescadorTag  = "pescador"
	AlpendreTag  = "alpendre"
	SobradoTag   = "sobrado"
	VendaTag     = "venda"
	QuintaTag    = "quinta"
	MoradiaTag   = "moradia"
	PredioTag    = "predio"
	ModernaTag   = "moderna"
	BlocoTag     = "bloco"
)

const (
	BuilderRole = "builder"
	// the stands the town's fields of trees are planted by: along the roads' green, and on
	// the open ground
	AvenueRole      = "avenue"
	StreetGreenRole = "street green"
	GardensRole     = "gardens"
)

const PlayerSide = "player"

// the walker's model, gram-madeira-square's made in Blender, and the clip of its walk; the
// pier and the guardrail the bridges are baked of, the game's own (models/make.py); the houses',
// gram-madeira-square's
const (
	WalkerModel    = "walker"
	WalkClip       = "Walk"
	PierModel      = "pier"
	RailModel      = "rail"
	ElementarModel = "casa-elementar"
	PescadorModel  = "casa-pescador"
	AlpendreModel  = "casa-alpendre"
	SobradoModel   = "casa-sobrado"
	VendaModel     = "venda"
	QuintaModel    = "quinta"
	MoradiaModel   = "moradia"
	PredioModel    = "predio"
	ModernaModel   = "casa-moderna"
	BlocoModel     = "bloco"
	SeModel        = "se"
	PicoModel      = "pico"
	LourencoModel  = "lourenco"
	TiagoModel     = "tiago"
	// the bays of a wall set along an outline, a storey's, the ground's and a door's: a
	// tenement's, and a slab's
	WallBay       = "bay-wall"
	GroundBay     = "bay-ground"
	DoorBay       = "bay-door"
	SlabWallBay   = "slab-wall"
	SlabGroundBay = "slab-ground"
	SlabDoorBay   = "slab-door"
)

// the kinds of road the road tool lays, sections of the level's road table: OpenStreetMap's
// highways
const (
	TrunkHighway       = "trunk"
	PrimaryHighway     = "primary"
	SecondaryHighway   = "secondary"
	TertiaryHighway    = "tertiary"
	ResidentialHighway = "residential"
	ServiceHighway     = "service"
	TrackHighway       = "track"
	PedestrianHighway  = "pedestrian"
)

// the kinds of the level's cells: the board's (mosaic/site's), then the ground's own and the
// sea's, as the level numbers them; and the water its ground is drawn with, no cell's kind
const (
	LaneCell       = "lane"
	PavementCell   = "pavement"
	VergeCell      = "verge"
	MiddleCell     = "middle"
	SectorCell     = "sector"
	IslandCell     = "island"
	BankCell       = "bank"
	SeparatorCell  = "separator"
	IsletCell      = "islet"
	SquareCell     = "square"
	PedestrianCell = "pedestrian"
	FootwayCell    = "footway"
	GreenCell      = "green"
	TrackCell      = "track"
	CrossingCell   = "crossing"
	StepsCell      = "steps"
	CarParkCell    = "car park"
	BuildingCell   = "building"
	EarthCell      = "earth"
	SeaCell        = "sea"
	StreamCell     = "stream"
	ChannelCell    = "channel"
	ConcreteCell   = "concrete"
	YardCell       = "yard"
	SteelCell      = "steel"
)
