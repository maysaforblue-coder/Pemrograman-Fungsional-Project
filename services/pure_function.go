package services

import "pemrograman-fungsional-project/models"

func SumNutrition(foods []models.Food) NutritionSummary {
	var total NutritionSummary

	for _, food := range foods {
		total.Calories += food.Calories
		total.Protein += food.Protein
		total.Carbs += food.Carbs
		total.Fat += food.Fat
	}

	return total
}
