package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/domain"
)

var seeds = []domain.Food{
	// Grains & starches
	{Name: "Rice, white", Calories: 1300, Protein: 27, Carbs: 280, Fat: 3},
	{Name: "Rice, brown", Calories: 1110, Protein: 26, Carbs: 230, Fat: 9},
	{Name: "Oats", Calories: 3890, Protein: 169, Carbs: 660, Fat: 69},
	{Name: "Pasta, cooked", Calories: 1310, Protein: 50, Carbs: 250, Fat: 10},
	{Name: "Bread, white", Calories: 2650, Protein: 90, Carbs: 490, Fat: 32},
	{Name: "Bread, whole wheat", Calories: 2470, Protein: 130, Carbs: 410, Fat: 30},
	{Name: "Potato, boiled", Calories: 870, Protein: 20, Carbs: 200, Fat: 1},
	{Name: "Sweet potato", Calories: 860, Protein: 20, Carbs: 200, Fat: 1},
	{Name: "Quinoa, cooked", Calories: 1200, Protein: 40, Carbs: 220, Fat: 20},
	{Name: "Corn", Calories: 860, Protein: 30, Carbs: 190, Fat: 10},
	{Name: "Tortilla, flour", Calories: 3120, Protein: 80, Carbs: 540, Fat: 70},
	{Name: "Granola", Calories: 4710, Protein: 100, Carbs: 640, Fat: 200},
	{Name: "Bagel", Calories: 2450, Protein: 100, Carbs: 480, Fat: 10},

	// Proteins — meat & fish
	{Name: "Chicken breast", Calories: 1650, Protein: 310, Carbs: 0, Fat: 36},
	{Name: "Salmon, atlantic", Calories: 2080, Protein: 200, Carbs: 0, Fat: 134},
	{Name: "Turkey breast", Calories: 1890, Protein: 290, Carbs: 0, Fat: 74},
	{Name: "Tuna, canned in water", Calories: 1160, Protein: 260, Carbs: 0, Fat: 10},
	{Name: "Ground beef, 80/20", Calories: 2540, Protein: 170, Carbs: 0, Fat: 200},
	{Name: "Beef, sirloin", Calories: 2070, Protein: 260, Carbs: 0, Fat: 110},
	{Name: "Pork loin", Calories: 2420, Protein: 270, Carbs: 0, Fat: 140},
	{Name: "Bacon", Calories: 5410, Protein: 370, Carbs: 14, Fat: 420},
	{Name: "Ham", Calories: 1450, Protein: 210, Carbs: 20, Fat: 60},
	{Name: "Shrimp", Calories: 990, Protein: 240, Carbs: 0, Fat: 3},
	{Name: "Cod", Calories: 820, Protein: 180, Carbs: 0, Fat: 7},
	{Name: "Sardines, canned", Calories: 2080, Protein: 250, Carbs: 0, Fat: 110},
	{Name: "Chicken, canned", Calories: 1500, Protein: 270, Carbs: 0, Fat: 45},

	// Proteins — plant & dairy
	{Name: "Egg, whole", Calories: 1430, Protein: 126, Carbs: 11, Fat: 96},
	{Name: "Tofu, firm", Calories: 760, Protein: 80, Carbs: 20, Fat: 40},
	{Name: "Greek yogurt, plain", Calories: 590, Protein: 100, Carbs: 40, Fat: 4},
	{Name: "Cottage cheese", Calories: 980, Protein: 110, Carbs: 30, Fat: 40},
	{Name: "Whey protein powder", Calories: 4000, Protein: 800, Carbs: 100, Fat: 50},
	{Name: "Edamame", Calories: 1210, Protein: 110, Carbs: 90, Fat: 50},

	// Dairy & fats
	{Name: "Whole milk", Calories: 610, Protein: 32, Carbs: 48, Fat: 33},
	{Name: "Milk, low-fat", Calories: 420, Protein: 30, Carbs: 50, Fat: 10},
	{Name: "Cheddar cheese", Calories: 4020, Protein: 250, Carbs: 10, Fat: 330},
	{Name: "Mozzarella", Calories: 3000, Protein: 220, Carbs: 20, Fat: 220},
	{Name: "Parmesan", Calories: 4310, Protein: 380, Carbs: 40, Fat: 290},
	{Name: "Cream cheese", Calories: 3420, Protein: 60, Carbs: 40, Fat: 340},
	{Name: "Sour cream", Calories: 1980, Protein: 20, Carbs: 50, Fat: 190},
	{Name: "Heavy cream", Calories: 3400, Protein: 20, Carbs: 30, Fat: 360},
	{Name: "Butter", Calories: 7170, Protein: 9, Carbs: 1, Fat: 810},

	// Oils
	{Name: "Olive oil", Calories: 8840, Protein: 0, Carbs: 0, Fat: 1000},
	{Name: "Coconut oil", Calories: 8620, Protein: 0, Carbs: 0, Fat: 1000},

	// Nuts & seeds
	{Name: "Almonds", Calories: 5790, Protein: 212, Carbs: 217, Fat: 499},
	{Name: "Walnuts", Calories: 6540, Protein: 150, Carbs: 140, Fat: 650},
	{Name: "Cashews", Calories: 5530, Protein: 180, Carbs: 300, Fat: 440},
	{Name: "Peanuts", Calories: 5670, Protein: 260, Carbs: 160, Fat: 490},
	{Name: "Peanut butter", Calories: 5880, Protein: 250, Carbs: 200, Fat: 500},
	{Name: "Chia seeds", Calories: 4860, Protein: 170, Carbs: 420, Fat: 310},
	{Name: "Flaxseeds", Calories: 5340, Protein: 180, Carbs: 290, Fat: 420},
	{Name: "Sunflower seeds", Calories: 5840, Protein: 210, Carbs: 200, Fat: 510},
	{Name: "Sesame seeds", Calories: 5730, Protein: 180, Carbs: 230, Fat: 500},

	// Legumes
	{Name: "Black beans, cooked", Calories: 1320, Protein: 90, Carbs: 240, Fat: 5},
	{Name: "Lentils, cooked", Calories: 1160, Protein: 90, Carbs: 200, Fat: 4},
	{Name: "Chickpeas, cooked", Calories: 1640, Protein: 90, Carbs: 270, Fat: 26},
	{Name: "Kidney beans, cooked", Calories: 1270, Protein: 90, Carbs: 230, Fat: 5},
	{Name: "Hummus", Calories: 1660, Protein: 80, Carbs: 140, Fat: 100},

	// Fruits
	{Name: "Banana", Calories: 890, Protein: 11, Carbs: 230, Fat: 3},
	{Name: "Apple", Calories: 520, Protein: 3, Carbs: 140, Fat: 2},
	{Name: "Orange", Calories: 470, Protein: 9, Carbs: 120, Fat: 1},
	{Name: "Strawberries", Calories: 320, Protein: 7, Carbs: 80, Fat: 3},
	{Name: "Blueberries", Calories: 570, Protein: 7, Carbs: 140, Fat: 3},
	{Name: "Mango", Calories: 600, Protein: 8, Carbs: 150, Fat: 4},
	{Name: "Grapes", Calories: 690, Protein: 7, Carbs: 180, Fat: 2},
	{Name: "Watermelon", Calories: 300, Protein: 6, Carbs: 80, Fat: 2},
	{Name: "Avocado", Calories: 1600, Protein: 20, Carbs: 90, Fat: 150},
	{Name: "Pineapple", Calories: 500, Protein: 5, Carbs: 130, Fat: 1},
	{Name: "Pear", Calories: 570, Protein: 4, Carbs: 150, Fat: 1},
	{Name: "Peach", Calories: 390, Protein: 9, Carbs: 100, Fat: 3},
	{Name: "Kiwi", Calories: 610, Protein: 11, Carbs: 150, Fat: 5},

	// Vegetables
	{Name: "Broccoli", Calories: 340, Protein: 30, Carbs: 70, Fat: 4},
	{Name: "Spinach", Calories: 230, Protein: 30, Carbs: 40, Fat: 4},
	{Name: "Carrots", Calories: 410, Protein: 9, Carbs: 100, Fat: 2},
	{Name: "Tomato", Calories: 180, Protein: 9, Carbs: 40, Fat: 2},
	{Name: "Cucumber", Calories: 160, Protein: 7, Carbs: 40, Fat: 1},
	{Name: "Bell pepper", Calories: 310, Protein: 10, Carbs: 60, Fat: 3},
	{Name: "Onion", Calories: 400, Protein: 11, Carbs: 90, Fat: 1},
	{Name: "Mushrooms", Calories: 220, Protein: 30, Carbs: 30, Fat: 3},
	{Name: "Zucchini", Calories: 170, Protein: 12, Carbs: 30, Fat: 3},
	{Name: "Kale", Calories: 490, Protein: 40, Carbs: 90, Fat: 9},
	{Name: "Lettuce", Calories: 150, Protein: 14, Carbs: 30, Fat: 2},
	{Name: "Green beans", Calories: 310, Protein: 18, Carbs: 70, Fat: 1},

	// More vegetables
	{Name: "Cauliflower", Calories: 250, Protein: 20, Carbs: 50, Fat: 3},
	{Name: "Asparagus", Calories: 200, Protein: 20, Carbs: 40, Fat: 1},
	{Name: "Celery", Calories: 140, Protein: 7, Carbs: 30, Fat: 2},
	{Name: "Garlic", Calories: 1490, Protein: 60, Carbs: 330, Fat: 5},

	// More snacks & misc proteins
	{Name: "Beef jerky", Calories: 4100, Protein: 330, Carbs: 110, Fat: 260},
	{Name: "Rice cakes", Calories: 3870, Protein: 80, Carbs: 810, Fat: 30},
	{Name: "Corn tortilla", Calories: 2180, Protein: 60, Carbs: 460, Fat: 20},
	{Name: "Pumpkin seeds", Calories: 5590, Protein: 300, Carbs: 110, Fat: 490},

	// Condiments & misc
	{Name: "Honey", Calories: 3040, Protein: 3, Carbs: 820, Fat: 0},
	{Name: "Dark chocolate, 70%", Calories: 5980, Protein: 80, Carbs: 460, Fat: 430},
	{Name: "Mayonnaise", Calories: 6800, Protein: 10, Carbs: 6, Fat: 750},
	{Name: "Soy sauce", Calories: 530, Protein: 80, Carbs: 50, Fat: 1},
	{Name: "Oat milk", Calories: 470, Protein: 10, Carbs: 70, Fat: 15},
	{Name: "Almond milk", Calories: 170, Protein: 6, Carbs: 14, Fat: 10},
	{Name: "Ketchup", Calories: 1010, Protein: 13, Carbs: 270, Fat: 1},
	{Name: "Mustard", Calories: 660, Protein: 37, Carbs: 57, Fat: 40},
	{Name: "Orange juice", Calories: 450, Protein: 7, Carbs: 104, Fat: 2},
	{Name: "Protein bar", Calories: 4000, Protein: 200, Carbs: 450, Fat: 140},
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("home dir: %v", err)
	}
	dbPath := filepath.Join(home, ".local/share/boba/boba.db")

	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("creating db dir: %v", err)
	}

	store, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("opening db: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	var inserted, skipped int
	for _, f := range seeds {
		if err := store.InsertFood(ctx, f); err != nil {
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
