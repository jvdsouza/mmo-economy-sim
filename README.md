# MMO Economy Simulator

A high-performance Go-based simulator for modeling MMO game economies, with a focus on comparing economies with and without bot activity.

## Overview

This simulator models a realistic MMO economy where players gather resources, craft items, and trade on a dynamic market. The primary goal is to study the economic impact of bots that automate farming activities, comparing market prices and behavior in bot-free vs bot-infested economies.

## Features

- **Gathering Skills**: Players collect resources with skill-based success rates that improve over time
- **Item Rarities**: Chance-based drops (Common, Uncommon, Rare, Epic, Legendary) with appropriate price multipliers
- **Crafting System**: Items can be combined to create new items with recipe requirements
- **Dynamic Market**: Supply/demand-based pricing that reflects rarity and market conditions
- **Bot Simulation**: Compare economies with varying bot spawn and ban rates
- **Player Behavior**: Agents decide whether to sell, use, or craft gathered items based on probabilities
- **Fast Simulation**: Built in Go for high-performance simulations (1000 ticks in ~250ms)
- **Data Export**: CSV export of all economic data for analysis
- **Visualization**: Python scripts to compare bot vs no-bot economies

## Quick Start

### Build and Run

```bash
# Build the simulator
make build

# Run the simulation
make run

# Or do both
make all
```

### Visualize Results

```bash
# Install Python dependencies (first time only)
make install-viz-deps

# Generate comparison plots
make visualize

# Or run the full workflow (clean, simulate, visualize)
make workflow
```

### Manual Execution

```bash
# Run directly with Go
go run cmd/simulator/main.go

# Build binary
go build -o simulator cmd/simulator/main.go
./simulator

# Generate plots
python3 scripts/visualize.py
```

## How It Works

### Simulation Flow

1. **Initialization**: Create players and optionally bots with starting gold and empty inventories
2. **Each Tick**:
   - Bots may spawn (based on spawn rate)
   - Agents perform gathering activities (collect resources with rarity rolls)
   - Agents decide to craft items (if they have ingredients)
   - Agents sell portions of inventory to market
   - Agents occasionally buy items they need
   - Market updates prices based on supply/demand
   - Bots may get banned (based on ban rate)
3. **Data Collection**: Statistics recorded every tick for analysis

### Agent Behavior

**Players**:
- Gather 2 resources per tick
- Sell 30% of gathered items
- 40% chance to craft when possible
- 20% chance to buy needed items
- Never get banned

**Bots**:
- Gather 5 resources per tick (more aggressive)
- Sell 90% of gathered items (flood the market)
- 10% chance to craft
- 5% chance to buy
- 0.5% chance to be banned each tick (configurable)

### Market Dynamics

Prices are determined by:
1. **Base Value**: Each item has a base gold value
2. **Rarity Multiplier**: Common (1x), Uncommon (3x), Rare (10x), Epic (50x), Legendary (250x)
3. **Supply/Demand Ratio**: When demand exceeds supply, prices rise. When supply exceeds demand, prices fall
4. **Price Elasticity**: Controls how quickly prices adjust (default 10% per tick)
5. **Price Bounds**: Prices clamped between 10% and 1000% of base value

### Example Items

**Resources** (gathered):
- Iron Ore (base: 10g) - Mining
- Wood (base: 5g) - Woodcutting
- Herbs (base: 8g) - Herbalism
- Magic Crystals (base: 25g) - Crystal Gathering
- Leather (base: 12g) - Hunting

**Crafted Items**:
- Iron Sword (base: 50g) - 5 Iron Ore + 2 Wood
- Wooden Bow (base: 40g) - 8 Wood
- Health Potion (base: 30g) - 4 Herbs + 1 Crystal
- Enchanted Staff (base: 100g) - 5 Uncommon Wood + 3 Rare Crystals
- Leather Armor (base: 60g) - 10 Leather + 3 Iron Ore

## Configuration

Edit `cmd/simulator/main.go` to customize:

```go
config := &simulation.Config{
    NumPlayers:      50,    // Number of player agents
    SimulationTicks: 1000,  // How long to run

    EnableBots:   true,     // Enable/disable bots
    InitialBots:  10,       // Starting bot count
    BotSpawnRate: 0.05,     // 5% chance per tick
    BotBanRate:   0.005,    // 0.5% ban chance per tick
    MaxBots:      100,      // Max concurrent bots

    PriceElasticity: 0.1,   // Market responsiveness
}
```

## Output

### CSV Files

The simulator generates CSV files in the `output/` directory:

- `{scenario}_general.csv` - Agent counts, trades, bans per tick
- `{scenario}_prices_{item}.csv` - Price history for each item by rarity

Where `{scenario}` is either `no_bots` or `with_bots`.

### Visualizations

The Python script generates:

- `comparison.png` - 4-panel comparison of key metrics
- `{item}_prices.png` - Price evolution by rarity for each item

## Architecture

```
mmo-economy-sim/
├── cmd/
│   └── simulator/          # Main entry point
│       └── main.go
├── internal/
│   ├── item/               # Item definitions & rarity system
│   │   └── item.go
│   ├── gathering/          # Resource collection mechanics
│   │   └── gathering.go
│   ├── crafting/           # Recipe system
│   │   └── crafting.go
│   ├── agent/              # Player & bot agents
│   │   └── agent.go
│   ├── market/             # Dynamic pricing & trading
│   │   └── market.go
│   └── simulation/         # Simulation engine
│       ├── simulation.go
│       └── export.go
├── scripts/
│   └── visualize.py        # Data visualization
├── output/                 # Generated CSV files & plots
├── Makefile
└── README.md
```

## Research Questions

This simulator can help answer:

1. **How do bots affect market prices?** Compare price trajectories with/without bots
2. **What's the impact of ban rates?** Vary `BotBanRate` to see equilibrium
3. **How does supply flooding affect crafted items?** Look at resource vs crafted prices
4. **What spawn rate overwhelms the economy?** Increase `BotSpawnRate` to find tipping points
5. **Do rare items behave differently?** Compare rarity tiers in bot economies

## Extending the Simulator

### Add New Items

Edit `registerItems()` in `cmd/simulator/main.go`:

```go
{
    ID:          "diamond",
    Name:        "Diamond",
    BaseValue:   100.0,
    IsResource:  true,
    IsTradeable: true,
},
```

### Add New Gathering Activities

Edit `registerGathering()`:

```go
{
    ID:           "gem_mining",
    Name:         "Gem Mining",
    ResourceID:   "diamond",
    BaseYield:    1,
    SkillFactor:  1.0,
    TimeRequired: 30,
},
```

### Add New Recipes

Edit `registerCrafting()`:

```go
{
    ID:       "craft_diamond_sword",
    OutputID: "diamond_sword",
    Ingredients: []crafting.Ingredient{
        {ItemID: "diamond", Quantity: 3, Rarity: item.Rare},
        {ItemID: "iron_ore", Quantity: 5, Rarity: item.Common},
    },
    Quantity: 1,
    SkillReq: 75,
},
```

## Performance

- **1000 ticks**: ~250ms
- **10,000 ticks**: ~2.5s
- **100,000 ticks**: ~25s

Performance scales linearly with ticks and agent count.

## License

MIT License - feel free to use and modify for your research!
