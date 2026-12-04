package models

type Recommendation struct {
	Plan       MealPlan            `json:"plan"`
	Comparison NutritionComparison `json:"comparison"`
	Score      float64             `json:"score"`
	Status     string              `json:"status"`
}