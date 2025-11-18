package gathering

import (
	"math/rand"

	"github.com/jvdsouza/mmo-economy-sim/internal/item"
)

// Activity represents a gathering activity (mining, herbalism, etc.)
type Activity struct {
	ID           string
	Name         string
	ResourceID   string // Item ID that can be gathered
	BaseYield    int    // Average items per gathering attempt
	SkillFactor  float64 // How much skill affects yield (0.0 - 1.0)
	TimeRequired int    // Time units required per gather
}

// Skill represents a player's gathering skill level
type Skill struct {
	ActivityID string
	Level      int     // 1-100
	Experience float64
}

// CalculateYield determines how many items are gathered
func (a *Activity) CalculateYield(skillLevel int, rng *rand.Rand) int {
	// Base yield + skill bonus
	skillBonus := float64(skillLevel) * a.SkillFactor * 0.01
	avgYield := float64(a.BaseYield) * (1.0 + skillBonus)

	// Add some randomness (±25%)
	variance := avgYield * 0.25
	yield := avgYield + (rng.Float64()*2.0-1.0)*variance

	if yield < 1 {
		yield = 1
	}

	return int(yield)
}

// DetermineRarity rolls for item rarity based on drop chances
func DetermineRarity(rng *rand.Rand) item.Rarity {
	roll := rng.Float64()
	cumulative := 0.0

	rarities := []item.Rarity{
		item.Legendary,
		item.Epic,
		item.Rare,
		item.Uncommon,
		item.Common,
	}

	for _, rarity := range rarities {
		cumulative += rarity.DropChance()
		if roll < cumulative {
			return rarity
		}
	}

	return item.Common
}

// Result represents the outcome of a gathering attempt
type Result struct {
	ItemID   string
	Rarity   item.Rarity
	Quantity int
}

// GatheringSystem manages gathering activities
type GatheringSystem struct {
	activities map[string]*Activity
}

// NewGatheringSystem creates a new gathering system
func NewGatheringSystem() *GatheringSystem {
	return &GatheringSystem{
		activities: make(map[string]*Activity),
	}
}

// RegisterActivity adds a gathering activity
func (gs *GatheringSystem) RegisterActivity(activity *Activity) {
	gs.activities[activity.ID] = activity
}

// GetActivity retrieves an activity by ID
func (gs *GatheringSystem) GetActivity(id string) (*Activity, bool) {
	activity, ok := gs.activities[id]
	return activity, ok
}

// Gather performs a gathering action
func (gs *GatheringSystem) Gather(activityID string, skillLevel int, rng *rand.Rand) (*Result, error) {
	activity, ok := gs.activities[activityID]
	if !ok {
		return nil, nil
	}

	quantity := activity.CalculateYield(skillLevel, rng)
	rarity := DetermineRarity(rng)

	return &Result{
		ItemID:   activity.ResourceID,
		Rarity:   rarity,
		Quantity: quantity,
	}, nil
}

// GetAllActivities returns all gathering activities
func (gs *GatheringSystem) GetAllActivities() []*Activity {
	activities := make([]*Activity, 0, len(gs.activities))
	for _, activity := range gs.activities {
		activities = append(activities, activity)
	}
	return activities
}
