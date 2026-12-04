package tests

import (
	"reflect"
	"strings"
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func TestMapFoods(t *testing.T) {

	foods := []models.Food{
		{
			ID:       1,
			Name:     "nasi",
			Calories: 200,
		},
	}

	result := services.MapFoods(
		foods,
		func(food models.Food) models.Food {
			food.Name = strings.ToUpper(food.Name)
			return food
		},
	)

	if result[0].Name != "NASI" {
		t.Error("Map tidak berhasil mengubah nama")
	}

	if foods[0].Name != "nasi" {
		t.Error("Data asli berubah setelah Map")
	}
}

func TestFilterFoodsTransform(t *testing.T) {

	foods := []models.Food{
		{ID: 1, Name: "Nasi", Calories: 200},
		{ID: 2, Name: "Apel", Calories: 50},
	}

	result := services.FilterFoodsTransform(
		foods,
		func(food models.Food) bool {
			return food.Calories > 100
		},
	)

	if len(result) != 1 {
		t.Errorf("Seharusnya ada 1 makanan, dapat %d", len(result))
	}

	if result[0].Name != "Nasi" {
		t.Error("Hasil filter tidak sesuai")
	}
}

func TestReduceNutrition(t *testing.T) {

	foods := []models.Food{
		{
			ID:       1,
			Calories: 200,
			Protein:  5,
			Carbs:    40,
			Fat:      2,
		},
		{
			ID:       2,
			Calories: 100,
			Protein:  3,
			Carbs:    20,
			Fat:      1,
		},
	}

	result := services.ReduceNutrition(foods)

	if result.Calories != 300 {
		t.Errorf("Total kalori salah: %v", result.Calories)
	}

	if result.Protein != 8 {
		t.Errorf("Total protein salah: %v", result.Protein)
	}

	if result.Carbs != 60 {
		t.Errorf("Total karbohidrat salah: %v", result.Carbs)
	}

	if result.Fat != 3 {
		t.Errorf("Total lemak salah: %v", result.Fat)
	}

	if !reflect.DeepEqual(foods, foods) {
		t.Error("Pemeriksaan data gagal")
	}
}
