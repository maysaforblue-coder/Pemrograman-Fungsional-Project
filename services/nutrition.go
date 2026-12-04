package services

import (
	"errors"

	"pemrograman-fungsional-project/models"
)

type NutritionSummary struct {
	Calories float64
	Protein  float64
	Carbs    float64
	Fat      float64
}

func CalculateNutrition(food models.Food, weight float64) (NutritionSummary, error) {
	if weight <= 0 {
		return NutritionSummary{}, errors.New("berat makanan harus lebih dari 0 gram")
	}

	if food.WeightGram <= 0 {
		return NutritionSummary{}, errors.New("berat acuan makanan tidak valid")
	}

	multiplier := weight / food.WeightGram

	result := NutritionSummary{
		Calories: food.Calories * multiplier,
		Protein:  food.Protein * multiplier,
		Carbs:    food.Carbs * multiplier,
		Fat:      food.Fat * multiplier,
	}

	return result, nil
}
