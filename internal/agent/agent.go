package agent

import (
	"math/rand"

	"github.com/jvdsouza/mmo-economy-sim/internal/crafting"
	"github.com/jvdsouza/mmo-economy-sim/internal/gathering"
	"github.com/jvdsouza/mmo-economy-sim/internal/item"
	"github.com/jvdsouza/mmo-economy-sim/internal/market"
)

// AgentType represents the type of agent
type AgentType int

const (
	Player AgentType = iota
	Bot
)

func (t AgentType) String() string {
	return [...]string{"Player", "Bot"}[t]
}

// Agent represents a player or bot in the economy
type Agent struct {
	ID       string
	Type     AgentType
	Active   bool
	Gold     float64
	RNG      *rand.Rand

	// Inventory: ItemID -> Rarity -> Quantity
	Inventory map[string]map[item.Rarity]int

	// Gathering skills: ActivityID -> Skill
	Skills map[string]*gathering.Skill

	// Behavior parameters
	SellProbability  float64 // % of gathered items to sell (rest used/crafted)
	CraftProbability float64 // % chance to craft when possible
	BuyProbability   float64 // % chance to buy needed items
	GatherRate       int     // Actions per tick

	// Bot-specific
	BanProbability float64 // Chance of being banned per tick
	DetectionLevel float64 // How detectable the bot is (0-1)
}

// NewAgent creates a new agent
func NewAgent(id string, agentType AgentType, rng *rand.Rand) *Agent {
	a := &Agent{
		ID:        id,
		Type:      agentType,
		Active:    true,
		Gold:      100.0, // Starting gold
		RNG:       rng,
		Inventory: make(map[string]map[item.Rarity]int),
		Skills:    make(map[string]*gathering.Skill),
	}

	// Set default behaviors
	if agentType == Player {
		a.SellProbability = 0.3   // Players sell 30% of gathered items
		a.CraftProbability = 0.4  // 40% chance to craft
		a.BuyProbability = 0.2    // 20% chance to buy
		a.GatherRate = 2          // 2 gather actions per tick
		a.BanProbability = 0.0    // Players don't get banned
		a.DetectionLevel = 0.0
	} else {
		a.SellProbability = 0.9   // Bots sell 90% of gathered items
		a.CraftProbability = 0.1  // 10% chance to craft
		a.BuyProbability = 0.05   // 5% chance to buy
		a.GatherRate = 5          // Bots gather more aggressively
		a.BanProbability = 0.01   // 1% chance to be banned per tick
		a.DetectionLevel = 0.5
	}

	return a
}

// AddItem adds an item to the agent's inventory
func (a *Agent) AddItem(itemID string, rarity item.Rarity, quantity int) {
	if a.Inventory[itemID] == nil {
		a.Inventory[itemID] = make(map[item.Rarity]int)
	}
	a.Inventory[itemID][rarity] += quantity
}

// RemoveItem removes an item from inventory
func (a *Agent) RemoveItem(itemID string, rarity item.Rarity, quantity int) bool {
	if a.Inventory[itemID] == nil {
		return false
	}
	if a.Inventory[itemID][rarity] < quantity {
		return false
	}
	a.Inventory[itemID][rarity] -= quantity
	return true
}

// GetItemCount returns the quantity of an item
func (a *Agent) GetItemCount(itemID string, rarity item.Rarity) int {
	if a.Inventory[itemID] == nil {
		return 0
	}
	return a.Inventory[itemID][rarity]
}

// GetSkillLevel returns the skill level for an activity
func (a *Agent) GetSkillLevel(activityID string) int {
	if skill, ok := a.Skills[activityID]; ok {
		return skill.Level
	}
	return 1 // Default skill level
}

// ImproveSkill increases skill level
func (a *Agent) ImproveSkill(activityID string, exp float64) {
	if _, ok := a.Skills[activityID]; !ok {
		a.Skills[activityID] = &gathering.Skill{
			ActivityID: activityID,
			Level:      1,
			Experience: 0,
		}
	}

	skill := a.Skills[activityID]
	skill.Experience += exp

	// Level up every 100 exp, max level 100
	if skill.Experience >= 100 && skill.Level < 100 {
		skill.Level++
		skill.Experience = 0
	}
}

// Gather performs a gathering action
func (a *Agent) Gather(gs *gathering.GatheringSystem, activityID string) *gathering.Result {
	if !a.Active {
		return nil
	}

	skillLevel := a.GetSkillLevel(activityID)
	result, err := gs.Gather(activityID, skillLevel, a.RNG)
	if err != nil {
		return nil
	}

	// Add items to inventory
	a.AddItem(result.ItemID, result.Rarity, result.Quantity)

	// Improve skill
	a.ImproveSkill(activityID, float64(result.Quantity)*0.5)

	return result
}

// DecideToSell determines if the agent wants to sell items
func (a *Agent) DecideToSell(itemID string, rarity item.Rarity) int {
	totalQty := a.GetItemCount(itemID, rarity)
	if totalQty == 0 {
		return 0
	}

	// Sell a portion based on sell probability
	sellQty := int(float64(totalQty) * a.SellProbability)

	// Add some randomness
	if a.RNG.Float64() < 0.5 {
		sellQty = int(float64(sellQty) * (0.5 + a.RNG.Float64()))
	}

	if sellQty > totalQty {
		sellQty = totalQty
	}

	return sellQty
}

// SellToMarket sells items to the market
func (a *Agent) SellToMarket(mkt *market.Market, itemID string, rarity item.Rarity, quantity int) bool {
	if !a.Active || quantity <= 0 {
		return false
	}

	if !a.RemoveItem(itemID, rarity, quantity) {
		return false
	}

	price := mkt.GetPrice(itemID, rarity)
	listing := &market.Listing{
		ItemID:   itemID,
		Rarity:   rarity,
		Quantity: quantity,
		SellerID: a.ID,
		Price:    price,
	}

	mkt.AddListing(listing)
	return true
}

// BuyFromMarket attempts to buy items from the market
func (a *Agent) BuyFromMarket(mkt *market.Market, tick int64, itemID string, rarity item.Rarity, quantity int) bool {
	if !a.Active {
		return false
	}

	price := mkt.GetPrice(itemID, rarity)
	totalCost := price * float64(quantity)

	// Check if agent has enough gold
	if a.Gold < totalCost {
		return false
	}

	purchased, cost := mkt.ExecuteTrade(tick, a.ID, itemID, rarity, quantity)
	if purchased > 0 {
		a.Gold -= cost
		a.AddItem(itemID, rarity, purchased)
		return true
	}

	return false
}

// Craft attempts to craft an item
func (a *Agent) Craft(cs *crafting.CraftingSystem, recipeID string) bool {
	if !a.Active {
		return false
	}

	recipe, ok := cs.GetRecipe(recipeID)
	if !ok {
		return false
	}

	// Check if we can craft
	if !recipe.CanCraft(a.Inventory) {
		return false
	}

	// Consume ingredients
	err := crafting.ConsumeIngredients(a.Inventory, recipe.Ingredients)
	if err != nil {
		return false
	}

	// Add output (crafted items are typically Common rarity)
	a.AddItem(recipe.OutputID, item.Common, recipe.Quantity)

	return true
}

// CheckBanned determines if a bot gets banned
func (a *Agent) CheckBanned() bool {
	if a.Type != Bot || !a.Active {
		return false
	}

	if a.RNG.Float64() < a.BanProbability {
		a.Active = false
		return true
	}

	return false
}
