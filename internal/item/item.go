package item

import "fmt"

// Rarity represents the rarity tier of an item
type Rarity int

const (
	Common Rarity = iota
	Uncommon
	Rare
	Epic
	Legendary
)

func (r Rarity) String() string {
	return [...]string{"Common", "Uncommon", "Rare", "Epic", "Legendary"}[r]
}

// RarityMultiplier returns the base price multiplier for a rarity
func (r Rarity) Multiplier() float64 {
	return [...]float64{1.0, 3.0, 10.0, 50.0, 250.0}[r]
}

// DropChance returns the probability of getting this rarity (out of 1.0)
func (r Rarity) DropChance() float64 {
	return [...]float64{0.60, 0.25, 0.10, 0.04, 0.01}[r]
}

// Item represents a tradeable item in the game
type Item struct {
	ID          string
	Name        string
	Rarity      Rarity
	BaseValue   float64 // Base market value
	IsResource  bool    // True if gathered, false if crafted
	IsTradeable bool    // Can be sold on market
}

// MarketValue calculates the market value considering rarity
func (i *Item) MarketValue() float64 {
	return i.BaseValue * i.Rarity.Multiplier()
}

func (i *Item) String() string {
	return fmt.Sprintf("%s (%s)", i.Name, i.Rarity)
}

// Registry holds all item definitions
type Registry struct {
	items map[string]*Item
}

// NewRegistry creates a new item registry
func NewRegistry() *Registry {
	return &Registry{
		items: make(map[string]*Item),
	}
}

// Register adds an item to the registry
func (r *Registry) Register(item *Item) {
	r.items[item.ID] = item
}

// Get retrieves an item by ID
func (r *Registry) Get(id string) (*Item, bool) {
	item, ok := r.items[id]
	return item, ok
}

// GetAll returns all registered items
func (r *Registry) GetAll() []*Item {
	items := make([]*Item, 0, len(r.items))
	for _, item := range r.items {
		items = append(items, item)
	}
	return items
}
