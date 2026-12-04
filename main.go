package main

import (
	"fmt"
	"log"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func main() {
	// Membaca data makanan dari JSON
	foods, err := services.LoadFoods("data/foods.json")
	if err != nil {
		log.Fatal("Gagal membaca data makanan:", err)
	}

	fmt.Println("===================================")
	fmt.Println(" SISTEM REKOMENDASI MENU MAKANAN")
	fmt.Println("===================================")

	// Menampilkan seluruh data makanan
	fmt.Println("\nDaftar Makanan:")

	for _, food := range foods {
		fmt.Printf(
			"%d. %s | Kategori: %s | Kalori: %.1f\n",
			food.ID,
			food.Name,
			food.Category,
			food.Calories,
		)
	}

	fmt.Printf("\nJumlah makanan: %d\n", len(foods))
	// Menghitung total nutrisi seluruh makanan
	totalNutrition := services.SumNutrition(foods)

	fmt.Println("\nTotal Nutrisi Seluruh Makanan:")
	fmt.Printf("Kalori      : %.2f kkal\n", totalNutrition.Calories)
	fmt.Printf("Protein     : %.2f gram\n", totalNutrition.Protein)
	fmt.Printf("Karbohidrat : %.2f gram\n", totalNutrition.Carbs)
	fmt.Printf("Lemak       : %.2f gram\n", totalNutrition.Fat)

	// Menyaring makanan tinggi protein
	highProtein := func(food models.Food) bool {
		return food.Protein >= 10
	}

	filteredFoods := services.FilterFoods(foods, highProtein)
	// Menyaring makanan berdasarkan preferensi pengguna
	preference := models.Preference{
		AvoidIngredients: []string{"Kedelai"},
		Categories:       []string{"Protein"},
	}

	preferenceFilter := services.BuildPreferenceFilter(preference)

	preferredFoods := services.FilterFoods(foods, preferenceFilter)

	fmt.Println("\nMakanan Sesuai Preferensi:")
	for _, food := range preferredFoods {
		fmt.Printf("- %s | Kategori: %s\n", food.Name, food.Category)
	}

	fmt.Println("\nMakanan dengan Protein Minimal 10 Gram:")

	for _, food := range filteredFoods {
		fmt.Printf(
			"- %s: %.1f gram protein\n",
			food.Name,
			food.Protein,
		)
	}

	// Contoh menghitung nutrisi berdasarkan berat
	if len(foods) > 0 {
		selectedFood := foods[0]
		weight := 150.0

		nutrition, err := services.CalculateNutrition(selectedFood, weight)
		if err != nil {
			log.Fatal("Gagal menghitung nutrisi:", err)
		}

		fmt.Printf("\nPerhitungan Nutrisi %s (%.0f gram):\n",
			selectedFood.Name,
			weight,
		)

		fmt.Printf("Kalori       : %.2f kkal\n", nutrition.Calories)
		fmt.Printf("Protein      : %.2f gram\n", nutrition.Protein)
		fmt.Printf("Karbohidrat  : %.2f gram\n", nutrition.Carbs)
		fmt.Printf("Lemak        : %.2f gram\n", nutrition.Fat)
	}
}
