package tests

import (
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func TestBuildPreferenceFilter(t *testing.T) {
	foods := []models.Food{
		{
			Name:        "Bayam",
			Category:    "Sayuran",
			Ingredients: []string{"Bayam"},
		},
		{
			Name:        "Tempe",
			Category:    "Protein",
			Ingredients: []string{"Kedelai"},
		},
		{
			Name:        "Wortel",
			Category:    "Sayuran",
			Ingredients: []string{"Wortel"},
		},
	}

	pref := models.Preference{
		AvoidIngredients: []string{"Kedelai"},
		Categories:       []string{"Sayuran"},
	}

	filter := services.BuildPreferenceFilter(pref)
	result := services.FilterFoods(foods, filter)

	if len(result) != 2 {
		t.Fatalf("Seharusnya ada 2 makanan, tetapi ditemukan %d", len(result))
	}

	if result[0].Name != "Bayam" {
		t.Errorf("Hasil pertama seharusnya Bayam")
	}

	if result[1].Name != "Wortel" {
		t.Errorf("Hasil kedua seharusnya Wortel")
	}
}
