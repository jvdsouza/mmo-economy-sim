package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jvdsouza/mmo-economy-sim/internal/crafting"
	"github.com/jvdsouza/mmo-economy-sim/internal/gathering"
	"github.com/jvdsouza/mmo-economy-sim/internal/item"
	"github.com/jvdsouza/mmo-economy-sim/internal/simulation"
)

func main() {
	fmt.Println("MMO Economy Simulator")
	fmt.Println("=====================\n")

	// Run simulation without bots
	fmt.Println("Running simulation WITHOUT bots...")
	simNoBots := createSimulation(false)
	setupWorld(simNoBots)

	startTime := time.Now()
	simNoBots.Run()
	duration := time.Since(startTime)

	fmt.Printf("Completed in %v\n", duration)
	simNoBots.PrintSummary()

	if err := simNoBots.ExportToCSV("output/no_bots"); err != nil {
		log.Printf("Error exporting no-bot data: %v", err)
	}

	// Run simulation with bots
	fmt.Println("\n" + string(make([]byte, 50)) + "\n")
	fmt.Println("Running simulation WITH bots...")
	simWithBots := createSimulation(true)
	setupWorld(simWithBots)

	startTime = time.Now()
	simWithBots.Run()
	duration = time.Since(startTime)

	fmt.Printf("Completed in %v\n", duration)
	simWithBots.PrintSummary()

	if err := simWithBots.ExportToCSV("output/with_bots"); err != nil {
		log.Printf("Error exporting bot data: %v", err)
	}

	fmt.Println("\nSimulation complete! Check the 'output/' directory for CSV files.")
}

func createSimulation(enableBots bool) *simulation.Simulation {
	config := &simulation.Config{
		NumPlayers:      50,
		SimulationTicks: 1000,
		RandomSeed:      time.Now().UnixNano(),

		EnableBots:   enableBots,
		InitialBots:  10,
		BotSpawnRate: 0.05,  // 5% chance per tick
		BotBanRate:   0.005, // 0.5% ban chance per tick
		MaxBots:      100,

		PriceElasticity: 0.1,
	}

	return simulation.NewSimulation(config)
}

func setupWorld(sim *simulation.Simulation) {
	// Register items
	registerItems(sim)

	// Register gathering activities
	registerGathering(sim)

	// Register crafting recipes
	registerCrafting(sim)

	// Initialize market for all items
	for _, itm := range sim.ItemRegistry.GetAll() {
		sim.Market.InitializeItem(itm)
	}
}

func registerItems(sim *simulation.Simulation) {
	items := []*item.Item{
		// Raw resources
		{
			ID:          "iron_ore",
			Name:        "Iron Ore",
			BaseValue:   10.0,
			IsResource:  true,
			IsTradeable: true,
		},
		{
			ID:          "wood",
			Name:        "Wood",
			BaseValue:   5.0,
			IsResource:  true,
			IsTradeable: true,
		},
		{
			ID:          "herbs",
			Name:        "Herbs",
			BaseValue:   8.0,
			IsResource:  true,
			IsTradeable: true,
		},
		{
			ID:          "crystals",
			Name:        "Magic Crystals",
			BaseValue:   25.0,
			IsResource:  true,
			IsTradeable: true,
		},
		{
			ID:          "leather",
			Name:        "Leather",
			BaseValue:   12.0,
			IsResource:  true,
			IsTradeable: true,
		},

		// Crafted items
		{
			ID:          "iron_sword",
			Name:        "Iron Sword",
			BaseValue:   50.0,
			IsResource:  false,
			IsTradeable: true,
		},
		{
			ID:          "wooden_bow",
			Name:        "Wooden Bow",
			BaseValue:   40.0,
			IsResource:  false,
			IsTradeable: true,
		},
		{
			ID:          "health_potion",
			Name:        "Health Potion",
			BaseValue:   30.0,
			IsResource:  false,
			IsTradeable: true,
		},
		{
			ID:          "enchanted_staff",
			Name:        "Enchanted Staff",
			BaseValue:   100.0,
			IsResource:  false,
			IsTradeable: true,
		},
		{
			ID:          "leather_armor",
			Name:        "Leather Armor",
			BaseValue:   60.0,
			IsResource:  false,
			IsTradeable: true,
		},
	}

	for _, itm := range items {
		sim.ItemRegistry.Register(itm)
	}
}

func registerGathering(sim *simulation.Simulation) {
	activities := []*gathering.Activity{
		{
			ID:           "mining",
			Name:         "Mining",
			ResourceID:   "iron_ore",
			BaseYield:    3,
			SkillFactor:  0.5,
			TimeRequired: 10,
		},
		{
			ID:           "woodcutting",
			Name:         "Woodcutting",
			ResourceID:   "wood",
			BaseYield:    5,
			SkillFactor:  0.4,
			TimeRequired: 8,
		},
		{
			ID:           "herbalism",
			Name:         "Herbalism",
			ResourceID:   "herbs",
			BaseYield:    4,
			SkillFactor:  0.6,
			TimeRequired: 12,
		},
		{
			ID:           "crystal_gathering",
			Name:         "Crystal Gathering",
			ResourceID:   "crystals",
			BaseYield:    2,
			SkillFactor:  0.8,
			TimeRequired: 20,
		},
		{
			ID:           "hunting",
			Name:         "Hunting",
			ResourceID:   "leather",
			BaseYield:    3,
			SkillFactor:  0.5,
			TimeRequired: 15,
		},
	}

	for _, activity := range activities {
		sim.GatherSystem.RegisterActivity(activity)
	}
}

func registerCrafting(sim *simulation.Simulation) {
	recipes := []*crafting.Recipe{
		{
			ID:       "craft_iron_sword",
			OutputID: "iron_sword",
			Ingredients: []crafting.Ingredient{
				{ItemID: "iron_ore", Quantity: 5, Rarity: item.Common},
				{ItemID: "wood", Quantity: 2, Rarity: item.Common},
			},
			Quantity: 1,
			SkillReq: 10,
		},
		{
			ID:       "craft_wooden_bow",
			OutputID: "wooden_bow",
			Ingredients: []crafting.Ingredient{
				{ItemID: "wood", Quantity: 8, Rarity: item.Common},
			},
			Quantity: 1,
			SkillReq: 5,
		},
		{
			ID:       "craft_health_potion",
			OutputID: "health_potion",
			Ingredients: []crafting.Ingredient{
				{ItemID: "herbs", Quantity: 4, Rarity: item.Common},
				{ItemID: "crystals", Quantity: 1, Rarity: item.Common},
			},
			Quantity: 3,
			SkillReq: 15,
		},
		{
			ID:       "craft_enchanted_staff",
			OutputID: "enchanted_staff",
			Ingredients: []crafting.Ingredient{
				{ItemID: "wood", Quantity: 5, Rarity: item.Uncommon},
				{ItemID: "crystals", Quantity: 3, Rarity: item.Rare},
			},
			Quantity: 1,
			SkillReq: 50,
		},
		{
			ID:       "craft_leather_armor",
			OutputID: "leather_armor",
			Ingredients: []crafting.Ingredient{
				{ItemID: "leather", Quantity: 10, Rarity: item.Common},
				{ItemID: "iron_ore", Quantity: 3, Rarity: item.Common},
			},
			Quantity: 1,
			SkillReq: 20,
		},
	}

	for _, recipe := range recipes {
		sim.CraftSystem.RegisterRecipe(recipe)
	}
}
