package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func main() {
	// 1. Membaca data makanan dari JSON (Aya)
	foods, err := services.LoadFoods("data/foods.json")
	if err != nil {
		log.Fatal("Gagal membaca data makanan:", err)
	}

	fmt.Println("===================================")
	fmt.Println(" SISTEM REKOMENDASI MENU MAKANAN")
	fmt.Println("===================================")

	// 2. Menampilkan seluruh data makanan (Aya)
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

	// 3. Menghitung total nutrisi seluruh makanan - Pure Function (Zera)
	totalNutrition := services.SumNutrition(foods)
	fmt.Println("\nTotal Nutrisi Seluruh Makanan (Pure Function):")
	fmt.Printf("Kalori      : %.2f kkal\n", totalNutrition.Calories)
	fmt.Printf("Protein     : %.2f gram\n", totalNutrition.Protein)
	fmt.Printf("Karbohidrat : %.2f gram\n", totalNutrition.Carbs)
	fmt.Printf("Lemak       : %.2f gram\n", totalNutrition.Fat)

	// 4. Menyaring makanan tinggi protein - First-Class & Higher-Order Function (Aya)
	highProtein := func(food models.Food) bool {
		return food.Protein >= 10
	}
	filteredFoods := services.FilterFoods(foods, highProtein)

	fmt.Println("\nMakanan dengan Protein Minimal 10 Gram:")
	for _, food := range filteredFoods {
		fmt.Printf("- %s: %.1f gram protein\n", food.Name, food.Protein)
	}

	// 5. Transformasi Map & Reduce pada makanan tinggi protein - Immutability (Nayla)
	mappedHighProtein := services.MapFoods(filteredFoods, func(food models.Food) models.Food {
		return services.CloneFood(food)
	})
	reducedHighProtein := services.ReduceNutrition(mappedHighProtein)

	fmt.Printf("\nHasil Map & Reduce (%d Makanan Tinggi Protein):\n", len(mappedHighProtein))
	fmt.Printf("Kalori      : %.2f kkal\n", reducedHighProtein.Calories)
	fmt.Printf("Protein     : %.2f gram\n", reducedHighProtein.Protein)
	fmt.Printf("Karbohidrat : %.2f gram\n", reducedHighProtein.Carbs)
	fmt.Printf("Lemak       : %.2f gram\n", reducedHighProtein.Fat)

	// 6. Menghitung nutrisi berdasarkan berat makanan tertentu (Aya)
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

	// 7. Penelusuran kategori bertingkat secara rekursif (Zera)
	categoryTree := services.BuildCategoryTree(foods)
	flattenedFoods := services.FlattenCategories(categoryTree)
	fmt.Printf("\nPenelusuran Rekursif Kategori: %d makanan dari %d subkategori\n",
		len(flattenedFoods),
		len(categoryTree[0].Children),
	)

	// 8. Pengujian Error Handling Fungsional untuk input tidak valid (Maysa)
	fmt.Println("\n===================================")
	fmt.Println(" PENGUJIAN VALIDASI INPUT (ERROR)")
	fmt.Println("===================================")
	invalidTarget := models.NutritionTarget{
		Calories: -500,
		Protein:  60,
		Carbs:    250,
		Fat:      65,
	}
	if valErr := services.ValidateTarget(invalidTarget); valErr != nil {
		fmt.Printf("Input tidak valid berhasil ditangani: %v\n", valErr)
	}

	// 9. Input Target Nutrisi & Preferensi dari Pengguna (Maysa)
	fmt.Println("\n===================================")
	fmt.Println(" INPUT TARGET & PREFERENSI PENGGUNA")
	fmt.Println("===================================")
	reader := bufio.NewReader(os.Stdin)

	inCal, errCal := promptFloat(reader, "Target Kalori (kkal)", 2000)
	inPro, errPro := promptFloat(reader, "Target Protein (gram)", 60)
	inCarb, errCarb := promptFloat(reader, "Target Karbohidrat (gram)", 275)
	inFat, errFat := promptFloat(reader, "Target Lemak (gram)", 65)

	if errCal != nil || errPro != nil || errCarb != nil || errFat != nil {
		fmt.Println("\nInput tidak valid: target nutrisi harus berupa angka.")
		return
	}

	fmt.Print("Bahan yang dihindari (pisahkan koma, Enter = Kedelai, ketik '-' jika tidak ada): ")
	rawAvoid, _ := reader.ReadString('\n')
	rawAvoid = strings.TrimSpace(rawAvoid)

	var avoidList []string
	if rawAvoid == "" {
		avoidList = []string{"Kedelai"}
	} else if rawAvoid != "-" {
		for _, item := range strings.Split(rawAvoid, ",") {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				avoidList = append(avoidList, trimmed)
			}
		}
	}

	userTarget := models.NutritionTarget{
		Calories: inCal,
		Protein:  inPro,
		Carbs:    inCarb,
		Fat:      inFat,
	}
	userPref := models.Preference{
		AvoidIngredients: avoidList,
		Categories:       []string{"Karbohidrat", "Protein", "Sayuran", "Buah"},
	}

	// 10. Menyaring makanan sesuai preferensi pengguna - Closure (Zera)
	preferenceFilter := services.BuildPreferenceFilter(userPref)
	preferredFoods := services.FilterFoods(foods, preferenceFilter)
	fmt.Printf("\nMakanan Lolos Filter Preferensi: %d dari %d makanan\n",
		len(preferredFoods),
		len(foods),
	)

	// 11. Menjalankan Pipeline Rekomendasi & Evaluasi Konkuren (Nayla & Maysa)
	userRecs, userErr := services.Recommend(userTarget, userPref, foods)
	if userErr != nil {
		fmt.Printf("\nGagal memproses rekomendasi: %v\n", userErr)
		return
	}

	fmt.Println("\n===================================")
	fmt.Println(" HASIL REKOMENDASI MENU HARIAN")
	fmt.Println("===================================")
	for _, userRec := range userRecs {
		fmt.Printf("\n%s | Skor Kecocokan: %.2f%% | Status: %s\n",
			userRec.Plan.Name,
			userRec.Score,
			userRec.Status,
		)

		meals := []models.Meal{
			userRec.Plan.Breakfast,
			userRec.Plan.Lunch,
			userRec.Plan.Dinner,
		}

		for _, meal := range meals {
			fmt.Printf("\n  %s:\n", meal.Name)
			for _, food := range meal.Foods {
				fmt.Printf("  - %s (%.1f kkal)\n", food.Name, food.Calories)
			}
			mealNutrition := services.ReduceNutrition(meal.Foods)
			fmt.Printf("    Subtotal: %.2f kkal | Protein: %.2fg | Karbo: %.2fg | Lemak: %.2fg\n",
				mealNutrition.Calories,
				mealNutrition.Protein,
				mealNutrition.Carbs,
				mealNutrition.Fat,
			)
		}

		fmt.Println("\n  Total Nutrisi Harian vs Target:")
		fmt.Printf("  Kalori      : %.2f / %.2f kkal (Selisih: %+.2f kkal)\n",
			userRec.Comparison.Actual.Calories,
			userRec.Comparison.Target.Calories,
			userRec.Comparison.Difference.Calories,
		)
		fmt.Printf("  Protein     : %.2f / %.2f gram\n",
			userRec.Comparison.Actual.Protein,
			userRec.Comparison.Target.Protein,
		)
		fmt.Printf("  Karbohidrat : %.2f / %.2f gram\n",
			userRec.Comparison.Actual.Carbs,
			userRec.Comparison.Target.Carbs,
		)
		fmt.Printf("  Lemak       : %.2f / %.2f gram\n",
			userRec.Comparison.Actual.Fat,
			userRec.Comparison.Target.Fat,
		)
	}
}

func promptFloat(reader *bufio.Reader, label string, defaultVal float64) (float64, error) {
	fmt.Printf("%s [Enter = %.0f]: ", label, defaultVal)
	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultVal, nil
	}
	return strconv.ParseFloat(input, 64)
}