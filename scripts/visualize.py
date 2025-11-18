#!/usr/bin/env python3
"""
Visualization script for MMO Economy Simulator
Compares bot vs no-bot economies
"""

import os
import sys
import pandas as pd
import matplotlib.pyplot as plt
from pathlib import Path


def load_data(prefix):
    """Load simulation data from CSV files"""
    general_file = f"{prefix}_general.csv"

    if not os.path.exists(general_file):
        print(f"Error: {general_file} not found")
        return None, {}

    general_df = pd.read_csv(general_file)

    # Load price data for all items
    price_data = {}
    output_dir = Path(prefix).parent
    for price_file in output_dir.glob(f"{Path(prefix).stem}_prices_*.csv"):
        item_name = price_file.stem.replace(f"{Path(prefix).stem}_prices_", "")
        price_data[item_name] = pd.read_csv(price_file)

    return general_df, price_data


def plot_comparison(no_bots_general, with_bots_general, no_bots_prices, with_bots_prices):
    """Create comparison plots"""

    # Create figure with subplots
    fig, axes = plt.subplots(2, 2, figsize=(15, 10))
    fig.suptitle('MMO Economy: Bot Impact Analysis', fontsize=16, fontweight='bold')

    # 1. Active agents over time
    ax = axes[0, 0]
    ax.plot(no_bots_general['Tick'], no_bots_general['ActivePlayers'],
            label='Players (No Bots)', color='blue', linewidth=2)
    ax.plot(with_bots_general['Tick'], with_bots_general['ActivePlayers'],
            label='Players (With Bots)', color='blue', linestyle='--', linewidth=2)
    ax.plot(with_bots_general['Tick'], with_bots_general['ActiveBots'],
            label='Bots', color='red', linewidth=2)
    ax.set_xlabel('Tick')
    ax.set_ylabel('Agent Count')
    ax.set_title('Active Agents Over Time')
    ax.legend()
    ax.grid(True, alpha=0.3)

    # 2. Trade volume comparison
    ax = axes[0, 1]
    ax.plot(no_bots_general['Tick'], no_bots_general['TotalTrades'],
            label='No Bots', color='green', linewidth=2)
    ax.plot(with_bots_general['Tick'], with_bots_general['TotalTrades'],
            label='With Bots', color='orange', linewidth=2)
    ax.set_xlabel('Tick')
    ax.set_ylabel('Total Trades')
    ax.set_title('Market Activity (Total Trades)')
    ax.legend()
    ax.grid(True, alpha=0.3)

    # 3. Price comparison for a sample item (iron_ore, Common rarity)
    ax = axes[1, 0]
    if 'iron_ore' in no_bots_prices and 'iron_ore' in with_bots_prices:
        no_bot_iron = no_bots_prices['iron_ore']
        with_bot_iron = with_bots_prices['iron_ore']

        ax.plot(no_bot_iron['Tick'], no_bot_iron['Common'],
                label='No Bots', color='blue', linewidth=2)
        ax.plot(with_bot_iron['Tick'], with_bot_iron['Common'],
                label='With Bots', color='red', linewidth=2)
        ax.set_xlabel('Tick')
        ax.set_ylabel('Price')
        ax.set_title('Iron Ore (Common) Price Comparison')
        ax.legend()
        ax.grid(True, alpha=0.3)

    # 4. Banned bots over time
    ax = axes[1, 1]
    ax.plot(with_bots_general['Tick'], with_bots_general['BannedBots'],
            color='darkred', linewidth=2)
    ax.set_xlabel('Tick')
    ax.set_ylabel('Cumulative Banned Bots')
    ax.set_title('Bot Bans Over Time')
    ax.grid(True, alpha=0.3)

    plt.tight_layout()
    plt.savefig('output/comparison.png', dpi=300, bbox_inches='tight')
    print("Saved comparison plot to output/comparison.png")
    plt.show()


def plot_all_item_prices(no_bots_prices, with_bots_prices):
    """Plot price evolution for all items"""

    all_items = set(no_bots_prices.keys()) | set(with_bots_prices.keys())

    for item_name in all_items:
        fig, axes = plt.subplots(1, 2, figsize=(15, 5))
        fig.suptitle(f'{item_name.replace("_", " ").title()} - Price by Rarity',
                     fontsize=14, fontweight='bold')

        rarities = ['Common', 'Uncommon', 'Rare', 'Epic', 'Legendary']
        colors = ['gray', 'green', 'blue', 'purple', 'orange']

        # No bots
        ax = axes[0]
        if item_name in no_bots_prices:
            df = no_bots_prices[item_name]
            for rarity, color in zip(rarities, colors):
                if rarity in df.columns:
                    ax.plot(df['Tick'], df[rarity], label=rarity, color=color, linewidth=2)
        ax.set_xlabel('Tick')
        ax.set_ylabel('Price')
        ax.set_title('Without Bots')
        ax.legend()
        ax.grid(True, alpha=0.3)

        # With bots
        ax = axes[1]
        if item_name in with_bots_prices:
            df = with_bots_prices[item_name]
            for rarity, color in zip(rarities, colors):
                if rarity in df.columns:
                    ax.plot(df['Tick'], df[rarity], label=rarity, color=color, linewidth=2)
        ax.set_xlabel('Tick')
        ax.set_ylabel('Price')
        ax.set_title('With Bots')
        ax.legend()
        ax.grid(True, alpha=0.3)

        plt.tight_layout()
        plt.savefig(f'output/{item_name}_prices.png', dpi=300, bbox_inches='tight')
        print(f"Saved {item_name} price plot")
        plt.close()


def main():
    print("MMO Economy Simulator - Visualization Tool")
    print("=" * 50)

    # Load data
    print("\nLoading data...")
    no_bots_general, no_bots_prices = load_data("output/no_bots")
    with_bots_general, with_bots_prices = load_data("output/with_bots")

    if no_bots_general is None or with_bots_general is None:
        print("Error: Could not load simulation data")
        print("Please run the simulator first: go run cmd/simulator/main.go")
        sys.exit(1)

    print(f"Loaded {len(no_bots_prices)} item price datasets")

    # Create visualizations
    print("\nGenerating comparison plots...")
    plot_comparison(no_bots_general, with_bots_general, no_bots_prices, with_bots_prices)

    print("\nGenerating individual item price plots...")
    plot_all_item_prices(no_bots_prices, with_bots_prices)

    print("\nVisualization complete!")
    print("Check the 'output/' directory for generated plots.")


if __name__ == "__main__":
    main()
