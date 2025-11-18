package simulation

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"github.com/jvdsouza/mmo-economy-sim/internal/item"
)

// ExportToCSV exports simulation statistics to CSV files
func (s *Simulation) ExportToCSV(prefix string) error {
	// Export general stats
	if err := s.exportGeneralStats(prefix + "_general.csv"); err != nil {
		return err
	}

	// Export price data for each item
	for _, itm := range s.ItemRegistry.GetAll() {
		filename := fmt.Sprintf("%s_prices_%s.csv", prefix, itm.ID)
		if err := s.exportPriceData(itm.ID, filename); err != nil {
			return err
		}
	}

	return nil
}

func (s *Simulation) exportGeneralStats(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header
	header := []string{
		"Tick",
		"ActivePlayers",
		"ActiveBots",
		"BannedBots",
		"TotalTrades",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Data
	for _, stat := range s.Stats {
		row := []string{
			strconv.FormatInt(stat.Tick, 10),
			strconv.Itoa(stat.ActivePlayers),
			strconv.Itoa(stat.ActiveBots),
			strconv.Itoa(stat.BannedBots),
			strconv.Itoa(stat.TotalTrades),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

func (s *Simulation) exportPriceData(itemID string, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header
	header := []string{"Tick"}
	for rarity := item.Common; rarity <= item.Legendary; rarity++ {
		header = append(header, rarity.String())
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Data
	for _, stat := range s.Stats {
		row := []string{strconv.FormatInt(stat.Tick, 10)}

		if itemPrices, ok := stat.Prices[itemID]; ok {
			for rarity := item.Common; rarity <= item.Legendary; rarity++ {
				price := itemPrices[rarity]
				row = append(row, fmt.Sprintf("%.2f", price))
			}
		} else {
			for rarity := item.Common; rarity <= item.Legendary; rarity++ {
				row = append(row, "0.00")
			}
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// PrintSummary prints a summary of the simulation
func (s *Simulation) PrintSummary() {
	if len(s.Stats) == 0 {
		fmt.Println("No statistics collected")
		return
	}

	lastStat := s.Stats[len(s.Stats)-1]

	fmt.Println("\n=== Simulation Summary ===")
	fmt.Printf("Total Ticks: %d\n", s.CurrentTick)
	fmt.Printf("Active Players: %d\n", lastStat.ActivePlayers)
	fmt.Printf("Active Bots: %d\n", lastStat.ActiveBots)
	fmt.Printf("Banned Bots: %d\n", lastStat.BannedBots)
	fmt.Printf("Total Trades: %d\n", lastStat.TotalTrades)

	fmt.Println("\n=== Final Prices ===")
	for itemID, rarityPrices := range lastStat.Prices {
		itm, ok := s.ItemRegistry.Get(itemID)
		if !ok {
			continue
		}

		fmt.Printf("\n%s:\n", itm.Name)
		for rarity := item.Common; rarity <= item.Legendary; rarity++ {
			price := rarityPrices[rarity]
			basePrice := itm.BaseValue * rarity.Multiplier()
			change := ((price - basePrice) / basePrice) * 100
			fmt.Printf("  %s: %.2f (%.1f%% from base)\n", rarity, price, change)
		}
	}
	fmt.Println()
}
