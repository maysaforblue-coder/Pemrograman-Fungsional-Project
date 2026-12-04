package services

import "pemrograman-fungsional-project/models"

// CloneFood membuat salinan Food.
// Ingredients juga disalin agar tidak berbagi slice dengan data asli.
func CloneFood(food models.Food) models.Food {
	copiedFood := food

	copiedFood.Ingredients = append(
		[]string(nil),
		food.Ingredients...,
	)

	return copiedFood
}

// CloneFoods membuat salinan seluruh daftar makanan.
func CloneFoods(foods []models.Food) []models.Food {
	result := make([]models.Food, len(foods))

	for i, food := range foods {
		result[i] = CloneFood(food)
	}

	return result
}
