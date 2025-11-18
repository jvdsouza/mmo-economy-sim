package simulation

import (
	"fmt"
	"math/rand"

	"github.com/jvdsouza/mmo-economy-sim/internal/agent"
	"github.com/jvdsouza/mmo-economy-sim/internal/crafting"
	"github.com/jvdsouza/mmo-economy-sim/internal/gathering"
	"github.com/jvdsouza/mmo-economy-sim/internal/item"
	"github.com/jvdsouza/mmo-economy-sim/internal/market"
)

// Config holds simulation configuration
type Config struct {
	// Basic settings
	NumPlayers      int
	SimulationTicks int64
	RandomSeed      int64

	// Bot settings
	EnableBots       bool
	InitialBots      int
	BotSpawnRate     float64 // Probability of new bot per tick
	BotBanRate       float64 // Base ban probability per tick
	MaxBots          int     // Maximum concurrent bots

	// Market settings
	PriceElasticity float64
}

// Statistics tracks simulation metrics
type Statistics struct {
	Tick          int64
	ActivePlayers int
	ActiveBots    int
	BannedBots    int
	TotalTrades   int

	// Price tracking by item and rarity
	Prices map[string]map[item.Rarity]float64

	// Volume tracking
	ItemsGathered map[string]int
	ItemsCrafted  map[string]int
	ItemsTraded   map[string]int
}

// Simulation manages the entire economy simulation
type Simulation struct {
	Config *Config
	RNG    *rand.Rand

	// Core systems
	ItemRegistry   *item.Registry
	GatherSystem   *gathering.GatheringSystem
	CraftSystem    *crafting.CraftingSystem
	Market         *market.Market

	// Agents
	Agents       []*agent.Agent
	nextAgentID  int
	bannedBots   int

	// Simulation state
	CurrentTick int64
	Stats       []*Statistics
}

// NewSimulation creates a new simulation
func NewSimulation(config *Config) *Simulation {
	rng := rand.New(rand.NewSource(config.RandomSeed))

	sim := &Simulation{
		Config:       config,
		RNG:          rng,
		ItemRegistry: item.NewRegistry(),
		GatherSystem: gathering.NewGatheringSystem(),
		CraftSystem:  crafting.NewCraftingSystem(),
		Market:       market.NewMarket(),
		Agents:       make([]*agent.Agent, 0),
		nextAgentID:  1,
		bannedBots:   0,
		CurrentTick:  0,
		Stats:        make([]*Statistics, 0),
	}

	// Set market parameters
	sim.Market.PriceElasticity = config.PriceElasticity

	return sim
}

// Initialize sets up the simulation world
func (s *Simulation) Initialize() {
	// This will be called to set up items, activities, recipes
	// Will be implemented in the main program
}

// AddPlayer creates a new player agent
func (s *Simulation) AddPlayer() *agent.Agent {
	id := fmt.Sprintf("player_%d", s.nextAgentID)
	s.nextAgentID++

	agentRNG := rand.New(rand.NewSource(s.RNG.Int63()))
	a := agent.NewAgent(id, agent.Player, agentRNG)
	s.Agents = append(s.Agents, a)

	return a
}

// AddBot creates a new bot agent
func (s *Simulation) AddBot() *agent.Agent {
	id := fmt.Sprintf("bot_%d", s.nextAgentID)
	s.nextAgentID++

	agentRNG := rand.New(rand.NewSource(s.RNG.Int63()))
	a := agent.NewAgent(id, agent.Bot, agentRNG)
	a.BanProbability = s.Config.BotBanRate
	s.Agents = append(s.Agents, a)

	return a
}

// GetActiveAgents returns all active agents
func (s *Simulation) GetActiveAgents() []*agent.Agent {
	active := make([]*agent.Agent, 0)
	for _, a := range s.Agents {
		if a.Active {
			active = append(active, a)
		}
	}
	return active
}

// GetActiveBotCount returns the number of active bots
func (s *Simulation) GetActiveBotCount() int {
	count := 0
	for _, a := range s.Agents {
		if a.Type == agent.Bot && a.Active {
			count++
		}
	}
	return count
}

// Run executes the simulation
func (s *Simulation) Run() {
	// Create initial agents
	for i := 0; i < s.Config.NumPlayers; i++ {
		s.AddPlayer()
	}

	if s.Config.EnableBots {
		for i := 0; i < s.Config.InitialBots; i++ {
			s.AddBot()
		}
	}

	// Run simulation
	for s.CurrentTick = 0; s.CurrentTick < s.Config.SimulationTicks; s.CurrentTick++ {
		s.Tick()
	}
}

// Tick executes one simulation step
func (s *Simulation) Tick() {
	// 1. Spawn new bots
	if s.Config.EnableBots {
		if s.RNG.Float64() < s.Config.BotSpawnRate {
			if s.GetActiveBotCount() < s.Config.MaxBots {
				s.AddBot()
			}
		}
	}

	// 2. Agent actions
	activeAgents := s.GetActiveAgents()
	for _, a := range activeAgents {
		// Gathering
		activities := s.GatherSystem.GetAllActivities()
		for i := 0; i < a.GatherRate && i < len(activities); i++ {
			// Pick a random activity
			activity := activities[a.RNG.Intn(len(activities))]
			a.Gather(s.GatherSystem, activity.ID)
		}

		// Crafting
		if a.RNG.Float64() < a.CraftProbability {
			recipes := s.CraftSystem.GetAllRecipes()
			if len(recipes) > 0 {
				recipe := recipes[a.RNG.Intn(len(recipes))]
				a.Craft(s.CraftSystem, recipe.ID)
			}
		}

		// Selling
		for itemID, rarities := range a.Inventory {
			for rarity, qty := range rarities {
				if qty > 0 {
					sellQty := a.DecideToSell(itemID, rarity)
					if sellQty > 0 {
						a.SellToMarket(s.Market, itemID, rarity, sellQty)
					}
				}
			}
		}

		// Buying (occasionally)
		if a.RNG.Float64() < a.BuyProbability {
			items := s.ItemRegistry.GetAll()
			if len(items) > 0 {
				randomItem := items[a.RNG.Intn(len(items))]
				randomRarity := item.Rarity(a.RNG.Intn(int(item.Legendary) + 1))
				s.Market.AddDemand(randomItem.ID, randomRarity, 1)
				a.BuyFromMarket(s.Market, s.CurrentTick, randomItem.ID, randomRarity, 1)
			}
		}
	}

	// 3. Update market prices
	s.Market.UpdatePrices()

	// 4. Ban bots
	if s.Config.EnableBots {
		for _, a := range s.Agents {
			if a.CheckBanned() {
				s.bannedBots++
			}
		}
	}

	// 5. Clean up old trades
	if s.CurrentTick%100 == 0 {
		s.Market.ClearOldTrades(s.CurrentTick - 100)
	}

	// 6. Collect statistics
	s.CollectStats()
}

// CollectStats records current simulation state
func (s *Simulation) CollectStats() {
	stats := &Statistics{
		Tick:          s.CurrentTick,
		ActivePlayers: 0,
		ActiveBots:    0,
		BannedBots:    s.bannedBots,
		TotalTrades:   len(s.Market.GetRecentTrades(0)),
		Prices:        make(map[string]map[item.Rarity]float64),
		ItemsGathered: make(map[string]int),
		ItemsCrafted:  make(map[string]int),
		ItemsTraded:   make(map[string]int),
	}

	// Count active agents
	for _, a := range s.Agents {
		if a.Active {
			if a.Type == agent.Player {
				stats.ActivePlayers++
			} else {
				stats.ActiveBots++
			}
		}
	}

	// Record prices
	for itemID, rarityStates := range s.Market.GetAllStates() {
		stats.Prices[itemID] = make(map[item.Rarity]float64)
		for rarity, state := range rarityStates {
			stats.Prices[itemID][rarity] = state.CurrentPrice
		}
	}

	// Trade volumes
	recentTrades := s.Market.GetRecentTrades(s.CurrentTick - 1)
	for _, trade := range recentTrades {
		stats.ItemsTraded[trade.ItemID] += trade.Quantity
	}

	s.Stats = append(s.Stats, stats)
}

// GetStatistics returns all collected statistics
func (s *Simulation) GetStatistics() []*Statistics {
	return s.Stats
}
