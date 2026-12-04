package services

import "pemrograman-fungsional-project/models"

// MAP
// Mengubah setiap Food menjadi Food baru.
func MapFoods(
	foods []models.Food,
	transform func(models.Food) models.Food,
) []models.Food {

	result := make([]models.Food, len(foods))

	for i, food := range foods {
		copiedFood := CloneFood(food)

		transformed := transform(copiedFood)

		result[i] = CloneFood(transformed)
	}

	return result
}

// FILTER
// Memilih makanan berdasarkan kondisi tertentu.
func FilterFoodsTransform(
	foods []models.Food,
	predicate func(models.Food) bool,
) []models.Food {

	result := make([]models.Food, 0)

	for _, food := range foods {
		copiedFood := CloneFood(food)

		if predicate(copiedFood) {
			result = append(result, copiedFood)
		}
	}

	return result
}

// REDUCE
// Menjumlahkan seluruh kandungan nutrisi makanan.
func ReduceNutrition(
	foods []models.Food,
) models.NutritionSummary {

	total := models.NutritionSummary{}

	for _, food := range foods {
		total.Calories += food.Calories
		total.Protein += food.Protein
		total.Carbs += food.Carbs
		total.Fat += food.Fat
	}

	return total
}
