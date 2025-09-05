package game

// Item represents an object that can be found in a room or carried by the player.
type Item struct {
	Name        string
	Description string
}

// Room represents a location in the game world.
type Room struct {
	Name        string
	Description string
	Exits       map[string]*Room
	Items       []*Item
}

// Player represents the user playing the game.
type Player struct {
	CurrentRoom *Room
	Inventory   []*Item
}

// Game represents the overall state of the game.
type Game struct {
	Player *Player
	Rooms  map[string]*Room
}

// NewGame initializes a new game state with rooms, items, and the player.
func NewGame() *Game {
	// Create items
	sword := &Item{Name: "sword", Description: "A sharp, gleaming sword."}

	// Create rooms
	forest := &Room{
		Name:        "Forest",
		Description: "You are in a dark forest. Paths lead north and east.",
		Exits:       make(map[string]*Room),
		Items:       []*Item{}, // No items in the forest initially
	}

	gave := &Room{
		Name:        "Cave Entrance",
		Description: "You see a dark cave entrance to the north. A path leads back south.",
		Exits:       make(map[string]*Room),
		Items:       []*Item{sword}, // The sword is here
	}

	dragonLair := &Room{
		Name:        "Dragon's Lair",
		Description: "A huge, sleeping dragon is here! This is it!",
		Exits:       make(map[string]*Room),
		Items:       []*Item{},
	}

	// Link rooms
	forest.Exits["north"] = gave
	forest.Exits["east"] = dragonLair // A shortcut?

	gave.Exits["south"] = forest
	gave.Exits["north"] = dragonLair

	dragonLair.Exits["south"] = gave
	dragonLair.Exits["west"] = forest

	// Create the player
	player := &Player{
		CurrentRoom: forest, // Start in the forest
		Inventory:   []*Item{},
	}

	// Create the game state
	game := &Game{
		Player: player,
		Rooms: map[string]*Room{
			"forest":     forest,
			"gave":       gave,
			"dragonLair": dragonLair,
		},
	}

	return game
}
