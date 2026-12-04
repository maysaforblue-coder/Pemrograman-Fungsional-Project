package services

import "pemrograman-fungsional-project/models"

func FlattenCategories(categories []models.Category) []models.Food {
	var result []models.Food

	for _, category := range categories {
		result = append(result, category.Foods...)

		result = append(
			result,
			FlattenCategories(category.Children)...,
		)
	}

	return result
}
