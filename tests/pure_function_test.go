package tests

import (
	"reflect"
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func TestSumNutrition(t *testing.T) {
	foods := []models.Food{
		{
			Name:     "Nasi",
			Calories: 175,
			Protein:  4,
			Carbs:    40,
			Fat:      1,
		},
		{
			Name:     "Tempe",
			Calories: 150,
			Protein:  14,
			Carbs:    8,
			Fat:      8,
		},
	}

	original := append([]models.Food(nil), foods...)

	result := services.SumNutrition(foods)

	if result.Calories != 325 {
		t.Errorf("Total kalori seharusnya 325, dapat %.2f", result.Calories)
	}

	if result.Protein != 18 {
		t.Errorf("Total protein seharusnya 18, dapat %.2f", result.Protein)
	}

	if result.Carbs != 48 {
		t.Errorf("Total karbohidrat seharusnya 48, dapat %.2f", result.Carbs)
	}

	if result.Fat != 9 {
		t.Errorf("Total lemak seharusnya 9, dapat %.2f", result.Fat)
	}

	if !reflect.DeepEqual(foods, original) {
		t.Error("Data makanan asli tidak boleh berubah")
	}
}

func TestSumNutritionEmpty(t *testing.T) {
	result := services.SumNutrition(nil)

	if result != (services.NutritionSummary{}) {
		t.Error("Hasil nutrisi dari daftar kosong seharusnya nol")
	}
}
