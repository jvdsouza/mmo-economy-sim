package market

import (
	"math"

	"github.com/jvdsouza/mmo-economy-sim/internal/item"
)

// Listing represents items for sale on the market
type Listing struct {
	ItemID   string
	Rarity   item.Rarity
	Quantity int
	SellerID string // Agent ID
	Price    float64
}

// MarketState tracks supply, demand, and pricing for each item
type MarketState struct {
	ItemID       string
	Rarity       item.Rarity
	Supply       int     // Total quantity available
	Demand       int     // How many agents want to buy
	CurrentPrice float64 // Current market price
	BasePrice    float64 // Base price from item definition
	PriceHistory []float64
}

// Market manages the economy
type Market struct {
	states   map[string]map[item.Rarity]*MarketState // ItemID -> Rarity -> State
	listings []*Listing
	trades   []*Trade

	// Market parameters
	PriceElasticity    float64 // How quickly prices adjust (0.0 - 1.0)
	MinPriceMultiplier float64 // Minimum price as % of base
	MaxPriceMultiplier float64 // Maximum price as % of base
}

// Trade records a completed transaction
type Trade struct {
	Tick     int64
	ItemID   string
	Rarity   item.Rarity
	Quantity int
	Price    float64
	BuyerID  string
	SellerID string
}

// NewMarket creates a new market
func NewMarket() *Market {
	return &Market{
		states:             make(map[string]map[item.Rarity]*MarketState),
		listings:           make([]*Listing, 0),
		trades:             make([]*Trade, 0),
		PriceElasticity:    0.1,
		MinPriceMultiplier: 0.1,
		MaxPriceMultiplier: 10.0,
	}
}

// InitializeItem sets up market state for an item
func (m *Market) InitializeItem(itm *item.Item) {
	if m.states[itm.ID] == nil {
		m.states[itm.ID] = make(map[item.Rarity]*MarketState)
	}

	for rarity := item.Common; rarity <= item.Legendary; rarity++ {
		basePrice := itm.BaseValue * rarity.Multiplier()
		m.states[itm.ID][rarity] = &MarketState{
			ItemID:       itm.ID,
			Rarity:       rarity,
			Supply:       0,
			Demand:       0,
			CurrentPrice: basePrice,
			BasePrice:    basePrice,
			PriceHistory: make([]float64, 0),
		}
	}
}

// GetPrice returns the current market price for an item
func (m *Market) GetPrice(itemID string, rarity item.Rarity) float64 {
	if rarityStates, ok := m.states[itemID]; ok {
		if state, ok := rarityStates[rarity]; ok {
			return state.CurrentPrice
		}
	}
	return 0
}

// AddListing adds items for sale
func (m *Market) AddListing(listing *Listing) {
	m.listings = append(m.listings, listing)

	// Update supply
	if state := m.getState(listing.ItemID, listing.Rarity); state != nil {
		state.Supply += listing.Quantity
	}
}

// AddDemand records that an agent wants to buy an item
func (m *Market) AddDemand(itemID string, rarity item.Rarity, quantity int) {
	if state := m.getState(itemID, rarity); state != nil {
		state.Demand += quantity
	}
}

// ExecuteTrade attempts to buy an item from the market
func (m *Market) ExecuteTrade(tick int64, buyerID, itemID string, rarity item.Rarity, quantity int) (purchased int, totalCost float64) {
	purchased = 0
	totalCost = 0.0

	// Find matching listings
	for i := len(m.listings) - 1; i >= 0 && purchased < quantity; i-- {
		listing := m.listings[i]
		if listing.ItemID == itemID && listing.Rarity == rarity {
			buyQty := min(listing.Quantity, quantity-purchased)

			totalCost += float64(buyQty) * listing.Price
			purchased += buyQty

			// Record trade
			m.trades = append(m.trades, &Trade{
				Tick:     tick,
				ItemID:   itemID,
				Rarity:   rarity,
				Quantity: buyQty,
				Price:    listing.Price,
				BuyerID:  buyerID,
				SellerID: listing.SellerID,
			})

			// Update listing
			listing.Quantity -= buyQty
			if listing.Quantity <= 0 {
				// Remove listing
				m.listings = append(m.listings[:i], m.listings[i+1:]...)
			}

			// Update supply
			if state := m.getState(itemID, rarity); state != nil {
				state.Supply -= buyQty
			}
		}
	}

	return purchased, totalCost
}

// UpdatePrices adjusts prices based on supply and demand
func (m *Market) UpdatePrices() {
	for _, rarityStates := range m.states {
		for _, state := range rarityStates {
			// Record current price in history
			state.PriceHistory = append(state.PriceHistory, state.CurrentPrice)

			// Calculate supply/demand ratio
			ratio := 1.0
			if state.Supply > 0 {
				ratio = float64(state.Demand) / float64(state.Supply)
			} else if state.Demand > 0 {
				ratio = 2.0 // High demand, no supply
			}

			// Adjust price based on ratio
			// ratio > 1: demand > supply, increase price
			// ratio < 1: supply > demand, decrease price
			priceChange := (ratio - 1.0) * m.PriceElasticity

			newPrice := state.CurrentPrice * (1.0 + priceChange)

			// Clamp to min/max
			minPrice := state.BasePrice * m.MinPriceMultiplier
			maxPrice := state.BasePrice * m.MaxPriceMultiplier
			newPrice = math.Max(minPrice, math.Min(maxPrice, newPrice))

			state.CurrentPrice = newPrice

			// Reset demand for next tick (supply is managed by listings)
			state.Demand = 0
		}
	}
}

// GetState returns market state for an item
func (m *Market) GetState(itemID string, rarity item.Rarity) *MarketState {
	return m.getState(itemID, rarity)
}

func (m *Market) getState(itemID string, rarity item.Rarity) *MarketState {
	if rarityStates, ok := m.states[itemID]; ok {
		if state, ok := rarityStates[rarity]; ok {
			return state
		}
	}
	return nil
}

// GetAllStates returns all market states
func (m *Market) GetAllStates() map[string]map[item.Rarity]*MarketState {
	return m.states
}

// GetRecentTrades returns trades from recent ticks
func (m *Market) GetRecentTrades(sinceTick int64) []*Trade {
	trades := make([]*Trade, 0)
	for _, trade := range m.trades {
		if trade.Tick >= sinceTick {
			trades = append(trades, trade)
		}
	}
	return trades
}

// ClearOldTrades removes trades older than specified tick
func (m *Market) ClearOldTrades(beforeTick int64) {
	newTrades := make([]*Trade, 0)
	for _, trade := range m.trades {
		if trade.Tick >= beforeTick {
			newTrades = append(newTrades, trade)
		}
	}
	m.trades = newTrades
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
