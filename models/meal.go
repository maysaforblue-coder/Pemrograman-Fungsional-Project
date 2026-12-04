package models

// Target nutrisi yang dimasukkan pengguna.
type NutritionTarget struct {
	Calories float64 `json:"calories"`
	Protein  float64 `json:"protein"`
	Carbs    float64 `json:"carbs"`
	Fat      float64 `json:"fat"`
}

// Hasil perhitungan nutrisi makanan.
type NutritionSummary struct {
	Calories float64 `json:"calories"`
	Protein  float64 `json:"protein"`
	Carbs    float64 `json:"carbs"`
	Fat      float64 `json:"fat"`
}

// Menyimpan satu jenis waktu makan.
type Meal struct {
	Name  string           `json:"name"`
	Foods []Food           `json:"foods"`
	Total NutritionSummary `json:"total"`
}

// Menyimpan satu kandidat menu harian.
type MealPlan struct {
	Name      string           `json:"name"`
	Breakfast Meal             `json:"breakfast"`
	Lunch     Meal             `json:"lunch"`
	Dinner    Meal             `json:"dinner"`
	Total     NutritionSummary `json:"total"`
}

// Perbandingan nutrisi dengan target.
type NutritionComparison struct {
	Target     NutritionTarget  `json:"target"`
	Actual     NutritionSummary `json:"actual"`
	Difference NutritionSummary `json:"difference"`
}
