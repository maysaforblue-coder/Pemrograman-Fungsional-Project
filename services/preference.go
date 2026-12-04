package services

import (
	"strings"

	"pemrograman-fungsional-project/models"
)

func BuildPreferenceFilter(pref models.Preference) FoodPredicate {
	return func(food models.Food) bool {

		// Filter berdasarkan kategori
		if len(pref.Categories) > 0 {
			categoryMatch := false

			for _, category := range pref.Categories {
				if strings.EqualFold(
					strings.TrimSpace(food.Category),
					strings.TrimSpace(category),
				) {
					categoryMatch = true
					break
				}
			}

			if !categoryMatch {
				return false
			}
		}

		// Filter berdasarkan bahan yang dihindari
		for _, avoided := range pref.AvoidIngredients {
			avoided = strings.TrimSpace(avoided)

			for _, ingredient := range food.Ingredients {
				if strings.EqualFold(
					strings.TrimSpace(ingredient),
					avoided,
				) {
					return false
				}
			}
		}

		return true
	}
}
