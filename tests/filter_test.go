package tests

import (
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func TestFilterFoods(t *testing.T) {
	foods := []models.Food{
		{
			ID:      1,
			Name:    "Tempe",
			Protein: 20.8,
		},
		{
			ID:      2,
			Name:    "Bayam",
			Protein: 0.9,
		},
	}

	highProtein := func(food models.Food) bool {
		return food.Protein >= 10
	}

	result := services.FilterFoods(foods, highProtein)

	if len(result) != 1 {
		t.Fatalf("Seharusnya ada 1 makanan, tetapi hasilnya %d", len(result))
	}

	if result[0].Name != "Tempe" {
		t.Errorf("Hasil penyaringan tidak sesuai")
	}
}
