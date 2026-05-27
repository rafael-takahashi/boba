package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/food"
)

var seeds = []food.Food{
	{Name: "Rice, white", Calories: 1300, Protein: 27, Carbs: 280, Fat: 3},
	{Name: "Rice, brown", Calories: 1110, Protein: 26, Carbs: 230, Fat: 9},
	{Name: "Chicken breast", Calories: 1650, Protein: 310, Carbs: 0, Fat: 36},
	{Name: "Olive oil", Calories: 8840, Protein: 0, Carbs: 0, Fat: 1000},
	{Name: "Oats", Calories: 3890, Protein: 169, Carbs: 660, Fat: 69},
	{Name: "Banana", Calories: 890, Protein: 11, Carbs: 230, Fat: 3},
	{Name: "Whole milk", Calories: 610, Protein: 32, Carbs: 48, Fat: 33},
	{Name: "Egg, whole", Calories: 1430, Protein: 126, Carbs: 11, Fat: 96},
	{Name: "Almonds", Calories: 5790, Protein: 212, Carbs: 217, Fat: 499},
	{Name: "Salmon, atlantic", Calories: 2080, Protein: 200, Carbs: 0, Fat: 134},
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("home dir: %v", err)
	}
	dbPath := filepath.Join(home, ".local/share/boba/boba.db")

	store, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("opening db: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	var inserted, skipped int
	for _, f := range seeds {
		if _, err := store.InsertFood(ctx, f); err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				skipped++
				continue
			}
			log.Fatalf("inserting %q: %v", f.Name, err)
		}
		fmt.Printf("  + %s\n", f.Name)
		inserted++
	}
	fmt.Printf("\nseeded %d foods (skipped %d existing)\n", inserted, skipped)
}
