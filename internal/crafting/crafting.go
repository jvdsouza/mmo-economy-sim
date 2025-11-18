package crafting

import (
	"fmt"

	"github.com/jvdsouza/mmo-economy-sim/internal/item"
)

// Ingredient represents a required item for crafting
type Ingredient struct {
	ItemID   string
	Quantity int
	Rarity   item.Rarity // Minimum rarity required
}

// Recipe defines how to craft an item
type Recipe struct {
	ID          string
	OutputID    string       // Item created
	Ingredients []Ingredient // Items required
	Quantity    int          // How many items produced
	SkillReq    int          // Minimum skill level required
}

// CanCraft checks if the recipe can be executed with given inventory
func (r *Recipe) CanCraft(inventory map[string]map[item.Rarity]int) bool {
	for _, ing := range r.Ingredients {
		itemRarities, ok := inventory[ing.ItemID]
		if !ok {
			return false
		}

		// Check if we have enough of the required rarity or better
		total := 0
		for rarity := ing.Rarity; rarity <= item.Legendary; rarity++ {
			total += itemRarities[rarity]
		}

		if total < ing.Quantity {
			return false
		}
	}
	return true
}

// CraftingSystem manages all recipes
type CraftingSystem struct {
	recipes map[string]*Recipe
}

// NewCraftingSystem creates a new crafting system
func NewCraftingSystem() *CraftingSystem {
	return &CraftingSystem{
		recipes: make(map[string]*Recipe),
	}
}

// RegisterRecipe adds a recipe
func (cs *CraftingSystem) RegisterRecipe(recipe *Recipe) {
	cs.recipes[recipe.ID] = recipe
}

// GetRecipe retrieves a recipe by ID
func (cs *CraftingSystem) GetRecipe(id string) (*Recipe, bool) {
	recipe, ok := cs.recipes[id]
	return recipe, ok
}

// GetRecipesForOutput finds all recipes that produce a specific item
func (cs *CraftingSystem) GetRecipesForOutput(outputID string) []*Recipe {
	recipes := make([]*Recipe, 0)
	for _, recipe := range cs.recipes {
		if recipe.OutputID == outputID {
			recipes = append(recipes, recipe)
		}
	}
	return recipes
}

// GetAllRecipes returns all recipes
func (cs *CraftingSystem) GetAllRecipes() []*Recipe {
	recipes := make([]*Recipe, 0, len(cs.recipes))
	for _, recipe := range cs.recipes {
		recipes = append(recipes, recipe)
	}
	return recipes
}

// ConsumeIngredients removes ingredients from inventory
func ConsumeIngredients(inventory map[string]map[item.Rarity]int, ingredients []Ingredient) error {
	// First verify we can consume
	for _, ing := range ingredients {
		itemRarities, ok := inventory[ing.ItemID]
		if !ok {
			return fmt.Errorf("missing item %s", ing.ItemID)
		}

		total := 0
		for rarity := ing.Rarity; rarity <= item.Legendary; rarity++ {
			total += itemRarities[rarity]
		}

		if total < ing.Quantity {
			return fmt.Errorf("insufficient quantity of %s", ing.ItemID)
		}
	}

	// Consume ingredients (prefer higher rarity)
	for _, ing := range ingredients {
		remaining := ing.Quantity
		for rarity := item.Legendary; rarity >= ing.Rarity && remaining > 0; rarity-- {
			available := inventory[ing.ItemID][rarity]
			toConsume := min(available, remaining)
			inventory[ing.ItemID][rarity] -= toConsume
			remaining -= toConsume
		}
	}

	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
