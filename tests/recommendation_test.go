package tests

import (
	"reflect"
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func sampleTestFoods() []models.Food {
	return []models.Food{
		{
			ID:          1,
			Name:        "Nasi",
			Category:    "Karbohidrat",
			Calories:    180,
			Protein:     3.0,
			Carbs:       39.8,
			Fat:         0.3,
			WeightGram:  100,
			Ingredients: []string{"Beras", "Air"},
		},
		{
			ID:          2,
			Name:        "Dada Ayam Rebus",
			Category:    "Protein",
			Calories:    250,
			Protein:     30.0,
			Carbs:       0,
			Fat:         12.0,
			WeightGram:  100,
			Ingredients: []string{"Dada ayam"},
		},
		{
			ID:          3,
			Name:        "Tempe",
			Category:    "Protein",
			Calories:    201,
			Protein:     20.8,
			Carbs:       13.5,
			Fat:         8.8,
			WeightGram:  100,
			Ingredients: []string{"Kedelai"},
		},
		{
			ID:          4,
			Name:        "Bayam Rebus",
			Category:    "Sayuran",
			Calories:    36,
			Protein:     2.9,
			Carbs:       6.5,
			Fat:         0.4,
			WeightGram:  100,
			Ingredients: []string{"Bayam"},
		},
		{
			ID:          5,
			Name:        "Pisang Ambon",
			Category:    "Buah",
			Calories:    99,
			Protein:     1.2,
			Carbs:       25.8,
			Fat:         0.2,
			WeightGram:  100,
			Ingredients: []string{"Pisang"},
		},
	}
}

func TestValidateTarget(t *testing.T) {
	valid := models.NutritionTarget{
		Calories: 2000,
		Protein:  60,
		Carbs:    250,
		Fat:      65,
	}
	if err := services.ValidateTarget(valid); err != nil {
		t.Errorf("Target valid seharusnya tidak error, dapat: %v", err)
	}

	invalidCalories := models.NutritionTarget{
		Calories: 0,
		Protein:  60,
		Carbs:    250,
		Fat:      65,
	}
	if err := services.ValidateTarget(invalidCalories); err == nil {
		t.Error("Target kalori 0 seharusnya mengembalikan error")
	}

	negativeMacro := models.NutritionTarget{
		Calories: 2000,
		Protein:  -10,
		Carbs:    250,
		Fat:      65,
	}
	if err := services.ValidateTarget(negativeMacro); err == nil {
		t.Error("Target makronutrisi negatif seharusnya mengembalikan error")
	}
}

func TestEvaluateCandidatesConcurrency(t *testing.T) {
	foods := sampleTestFoods()
	target := models.NutritionTarget{
		Calories: 1500,
		Protein:  60,
		Carbs:    200,
		Fat:      50,
	}

	candidates := services.GenerateMealCandidates(foods, target)
	results, err := services.EvaluateCandidates(candidates)
	if err != nil {
		t.Fatalf("EvaluateCandidates gagal: %v", err)
	}

	if len(results) != len(candidates) {
		t.Fatalf("Jumlah hasil evaluasi seharusnya %d, dapat %d", len(candidates), len(results))
	}

	for i, rec := range results {
		if rec.Plan.Name != candidates[i].Name {
			t.Errorf("Urutan hasil konkuren tidak deterministik pada indeks %d", i)
		}
		if rec.Score <= 0 {
			t.Errorf("Skor evaluasi seharusnya positif, dapat %v", rec.Score)
		}
	}

	if _, err := services.EvaluateCandidates(nil); err == nil {
		t.Error("Kandidat kosong seharusnya mengembalikan error")
	}
}

func TestRecommendPipeline(t *testing.T) {
	foods := sampleTestFoods()
	original := services.CloneFoods(foods)

	target := models.NutritionTarget{
		Calories: 1800,
		Protein:  60,
		Carbs:    220,
		Fat:      55,
	}

	pref := models.Preference{
		AvoidIngredients: []string{"Kedelai"},
	}

	recommendations, err := services.Recommend(target, pref, foods)
	if err != nil {
		t.Fatalf("Recommend pipeline gagal: %v", err)
	}

	if len(recommendations) == 0 {
		t.Fatal("Recommend seharusnya menghasilkan minimal 1 rekomendasi")
	}

	for _, rec := range recommendations {
		allMeals := []models.Meal{rec.Plan.Breakfast, rec.Plan.Lunch, rec.Plan.Dinner}
		for _, meal := range allMeals {
			for _, f := range meal.Foods {
				if f.Name == "Tempe" {
					t.Error("Makanan dengan bahan yang dihindari (Tempe/Kedelai) seharusnya tersaring")
				}
			}
		}
	}

	if !reflect.DeepEqual(foods, original) {
		t.Error("Data makanan awal berubah setelah menjalankan pipeline Recommend")
	}

	strictPref := models.Preference{
		Categories: []string{"KategoriTidakAda"},
	}
	if _, err := services.Recommend(target, strictPref, foods); err == nil {
		t.Error("Pipeline seharusnya mengembalikan error jika tidak ada makanan yang lolos filter")
	}
}