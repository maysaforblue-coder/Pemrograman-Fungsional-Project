package services

import "pemrograman-fungsional-project/models"

type FoodPredicate func(models.Food) bool

func FilterFoods(
	foods []models.Food,
	predicate FoodPredicate,
) []models.Food {

	var result []models.Food

	for _, food := range foods {
		if predicate(food) {
			result = append(result, food)
		}
	}

	return result
}
