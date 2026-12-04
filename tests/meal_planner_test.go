package tests

import (
	"reflect"
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func TestGenerateMealCandidates(t *testing.T) {

	foods := []models.Food{
		{
			ID:          1,
			Name:        "Nasi",
			Calories:    200,
			Protein:     4,
			Carbs:       45,
			Fat:         1,
			Ingredients: []string{"Beras"},
		},
		{
			ID:          2,
			Name:        "Telur",
			Calories:    150,
			Protein:     12,
			Carbs:       1,
			Fat:         10,
			Ingredients: []string{"Telur"},
		},
		{
			ID:          3,
			Name:        "Apel",
			Calories:    80,
			Protein:     1,
			Carbs:       20,
			Fat:         0,
			Ingredients: []string{"Apel"},
		},
		{
			ID:          4,
			Name:        "Ayam",
			Calories:    250,
			Protein:     30,
			Carbs:       0,
			Fat:         12,
			Ingredients: []string{"Ayam"},
		},
		{
			ID:          5,
			Name:        "Tempe",
			Calories:    160,
			Protein:     15,
			Carbs:       10,
			Fat:         8,
			Ingredients: []string{"Kedelai"},
		},
	}

	before := services.CloneFoods(foods)

	target := models.NutritionTarget{
		Calories: 2000,
		Protein:  100,
		Carbs:    250,
		Fat:      60,
	}

	result := services.GenerateMealCandidates(
		foods,
		target,
	)

	if len(result) != 3 {
		t.Fatalf("Seharusnya menghasilkan 3 kandidat")
	}

	if !reflect.DeepEqual(foods, before) {
		t.Error("Data makanan asli berubah!")
	}

	for _, candidate := range result {

		if candidate.Breakfast.Name != "Sarapan" {
			t.Error("Nama sarapan tidak sesuai")
		}

		if candidate.Lunch.Name != "Makan Siang" {
			t.Error("Nama makan siang tidak sesuai")
		}

		if candidate.Dinner.Name != "Makan Malam" {
			t.Error("Nama makan malam tidak sesuai")
		}
	}
}

func TestCompareNutrition(t *testing.T) {

	actual := models.NutritionSummary{
		Calories: 1800,
		Protein:  90,
		Carbs:    200,
		Fat:      50,
	}

	target := models.NutritionTarget{
		Calories: 2000,
		Protein:  100,
		Carbs:    250,
		Fat:      60,
	}

	result := services.CompareNutrition(actual, target)

	if result.Difference.Calories != 200 {
		t.Error("Perbandingan kalori salah")
	}

	if result.Difference.Protein != 10 {
		t.Error("Perbandingan protein salah")
	}
}
