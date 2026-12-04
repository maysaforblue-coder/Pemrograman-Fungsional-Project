package main

import (
	"fmt"
	"log"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func main() {
	// 1. Membaca data makanan dari JSON
	foods, err := services.LoadFoods("data/foods.json")
	if err != nil {
		log.Fatal("Gagal membaca data makanan:", err)
	}

	fmt.Println("===================================")
	fmt.Println(" SISTEM REKOMENDASI MENU MAKANAN")
	fmt.Println("===================================")

	// 2. Menampilkan seluruh data makanan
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

	// 3. Menghitung total nutrisi seluruh makanan
	totalNutrition := services.SumNutrition(foods)

	fmt.Println("\nTotal Nutrisi Seluruh Makanan:")
	fmt.Printf("Kalori      : %.2f kkal\n", totalNutrition.Calories)
	fmt.Printf("Protein     : %.2f gram\n", totalNutrition.Protein)
	fmt.Printf("Karbohidrat : %.2f gram\n", totalNutrition.Carbs)
	fmt.Printf("Lemak       : %.2f gram\n", totalNutrition.Fat)

	// 4. Menyaring makanan tinggi protein
	highProtein := func(food models.Food) bool {
		return food.Protein >= 10
	}

	filteredFoods := services.FilterFoods(foods, highProtein)

	fmt.Println("\nMakanan dengan Protein Minimal 10 Gram:")

	for _, food := range filteredFoods {
		fmt.Printf("- %s: %.1f gram protein\n", food.Name, food.Protein)
	}

	// 5. Menyaring makanan berdasarkan preferensi pengguna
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

	// 6. Menggunakan Map untuk transformasi data
	// Data asli tidak diubah karena setiap makanan disalin terlebih dahulu.
	mappedFoods := services.MapFoods(foods, func(food models.Food) models.Food {
		return services.CloneFood(food)
	})

	fmt.Println("\nHasil Transformasi Map:")
	fmt.Printf("Jumlah data hasil transformasi: %d\n", len(mappedFoods))

	// 7. Menggunakan Reduce untuk menghitung total nutrisi
	reducedNutrition := services.ReduceNutrition(mappedFoods)

	fmt.Println("\nHasil Reduce - Total Nutrisi:")
	fmt.Printf("Kalori      : %.2f kkal\n", reducedNutrition.Calories)
	fmt.Printf("Protein     : %.2f gram\n", reducedNutrition.Protein)
	fmt.Printf("Karbohidrat : %.2f gram\n", reducedNutrition.Carbs)
	fmt.Printf("Lemak       : %.2f gram\n", reducedNutrition.Fat)

	// 8. Contoh menghitung nutrisi berdasarkan berat makanan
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

		fmt.Printf("Kalori      : %.2f kkal\n", nutrition.Calories)
		fmt.Printf("Protein     : %.2f gram\n", nutrition.Protein)
		fmt.Printf("Karbohidrat : %.2f gram\n", nutrition.Carbs)
		fmt.Printf("Lemak       : %.2f gram\n", nutrition.Fat)
	}

	// 9. Menentukan target nutrisi harian pengguna
	target := models.NutritionTarget{
		Calories: 2000,
		Protein:  60,
		Carbs:    275,
		Fat:      65,
	}

	fmt.Println("\n===================================")
	fmt.Println(" TARGET NUTRISI HARIAN")
	fmt.Println("===================================")
	fmt.Printf("Kalori      : %.2f kkal\n", target.Calories)
	fmt.Printf("Protein     : %.2f gram\n", target.Protein)
	fmt.Printf("Karbohidrat : %.2f gram\n", target.Carbs)
	fmt.Printf("Lemak       : %.2f gram\n", target.Fat)

	// 10. Membuat kandidat menu makanan
	candidates := services.GenerateMealCandidates(preferredFoods, target)

	fmt.Println("\n===================================")
	fmt.Println(" KANDIDAT MENU MAKANAN")
	fmt.Println("===================================")

	if len(candidates) == 0 {
		fmt.Println("Belum ada kandidat menu yang dapat dibuat.")
	}

	// 11. Menampilkan setiap kandidat menu dan total nutrisinya
	for i, candidate := range candidates {
		fmt.Printf("\nKANDIDAT MENU %d\n", i+1)

		meals := []models.Meal{
			candidate.Breakfast,
			candidate.Lunch,
			candidate.Dinner,
		}

		var totalCalories, totalProtein, totalCarbs, totalFat float64

		for _, meal := range meals {
			fmt.Printf("\n%s:\n", meal.Name)

			for _, food := range meal.Foods {
				fmt.Printf("- %s\n", food.Name)
			}

			mealNutrition := services.ReduceNutrition(meal.Foods)

			fmt.Printf("  Kalori      : %.2f kkal\n", mealNutrition.Calories)
			fmt.Printf("  Protein     : %.2f gram\n", mealNutrition.Protein)
			fmt.Printf("  Karbohidrat : %.2f gram\n", mealNutrition.Carbs)
			fmt.Printf("  Lemak       : %.2f gram\n", mealNutrition.Fat)

			totalCalories += mealNutrition.Calories
			totalProtein += mealNutrition.Protein
			totalCarbs += mealNutrition.Carbs
			totalFat += mealNutrition.Fat
		}

		// 12. Membandingkan total nutrisi kandidat dengan target
		fmt.Println("\nTotal Nutrisi Kandidat:")
		fmt.Printf("Kalori      : %.2f / %.2f kkal\n", totalCalories, target.Calories)
		fmt.Printf("Protein     : %.2f / %.2f gram\n", totalProtein, target.Protein)
		fmt.Printf("Karbohidrat : %.2f / %.2f gram\n", totalCarbs, target.Carbs)
		fmt.Printf("Lemak       : %.2f / %.2f gram\n", totalFat, target.Fat)
	}
}
