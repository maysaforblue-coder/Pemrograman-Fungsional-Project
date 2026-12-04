package services

import (
	"fmt"
	"math"

	"pemrograman-fungsional-project/models"
)

// Memilih makanan untuk satu waktu makan.
func selectMealFoods(
	foods []models.Food,
	targetCalories float64,
	used map[int]bool,
	offset int,
) []models.Food {

	selected := make([]models.Food, 0)
	remaining := targetCalories

	for count := 0; count < 3; count++ {

		bestIndex := -1
		bestDifference := math.MaxFloat64

		for step := 0; step < len(foods); step++ {

			index := (offset + step) % len(foods)
			food := foods[index]

			if used[food.ID] {
				continue
			}

			difference := math.Abs(
				remaining - food.Calories,
			)

			if difference < bestDifference {
				bestDifference = difference
				bestIndex = index
			}
		}

		if bestIndex == -1 || remaining <= 0 {
			break
		}

		chosen := CloneFood(foods[bestIndex])

		selected = append(selected, chosen)
		used[chosen.ID] = true

		remaining -= chosen.Calories
	}

	return selected
}

// Membuat kandidat menu sarapan, siang, dan malam.
func GenerateMealCandidates(
	foods []models.Food,
	target models.NutritionTarget,
) []models.MealPlan {

	// MAP: membuat hasil transformasi berupa data baru.
	mappedFoods := MapFoods(
		foods,
		func(food models.Food) models.Food {
			food.Name = food.Name
			return food
		},
	)

	// FILTER: memilih makanan dengan data nutrisi valid.
	filteredFoods := FilterFoodsTransform(
		mappedFoods,
		func(food models.Food) bool {
			return food.Calories > 0 &&
				food.Protein >= 0 &&
				food.Carbs >= 0 &&
				food.Fat >= 0
		},
	)

	// Persentase pembagian target kalori.
	mealTargets := []float64{
		target.Calories * 0.25,
		target.Calories * 0.35,
		target.Calories * 0.40,
	}

	mealNames := []string{
		"Sarapan",
		"Makan Siang",
		"Makan Malam",
	}

	candidates := make([]models.MealPlan, 0, 3)

	// Membuat tiga alternatif kandidat.
	for candidateIndex := 0; candidateIndex < 3; candidateIndex++ {

		used := make(map[int]bool)

		meals := make([]models.Meal, 3)

		for i := 0; i < 3; i++ {

			selectedFoods := selectMealFoods(
				filteredFoods,
				mealTargets[i],
				used,
				candidateIndex,
			)

			meals[i] = models.Meal{
				Name:  mealNames[i],
				Foods: selectedFoods,
				Total: ReduceNutrition(selectedFoods),
			}
		}

		// REDUCE: menghitung seluruh nutrisi dalam satu hari.
		allFoods := make([]models.Food, 0)

		for _, meal := range meals {
			allFoods = append(allFoods, CloneFoods(meal.Foods)...)
		}

		total := ReduceNutrition(allFoods)

		plan := models.MealPlan{
			Name:      fmt.Sprintf("Kandidat %d", candidateIndex+1),
			Breakfast: meals[0],
			Lunch:     meals[1],
			Dinner:    meals[2],
			Total:     total,
		}

		candidates = append(candidates, plan)
	}

	return candidates
}

// Membandingkan hasil menu dengan target pengguna.
func CompareNutrition(
	actual models.NutritionSummary,
	target models.NutritionTarget,
) models.NutritionComparison {

	return models.NutritionComparison{
		Target: target,
		Actual: actual,
		Difference: models.NutritionSummary{
			Calories: target.Calories - actual.Calories,
			Protein:  target.Protein - actual.Protein,
			Carbs:    target.Carbs - actual.Carbs,
			Fat:      target.Fat - actual.Fat,
		},
	}
}
