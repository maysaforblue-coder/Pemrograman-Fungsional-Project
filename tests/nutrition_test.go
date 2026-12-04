package tests

import (
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func TestCalculateNutrition(t *testing.T) {
	food := models.Food{
		Name:       "Tempe",
		Calories:   201,
		Protein:    20.8,
		Carbs:      13.5,
		Fat:        8.8,
		WeightGram: 100,
	}

	result, err := services.CalculateNutrition(food, 50)

	if err != nil {
		t.Fatalf("Terjadi error: %v", err)
	}

	if result.Protein != 10.4 {
		t.Errorf("Protein seharusnya 10.4, tetapi hasilnya %v", result.Protein)
	}
}
