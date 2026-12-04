package services

import (
	"errors"

	"pemrograman-fungsional-project/models"
)

type FoodTransformStep func([]models.Food) []models.Food

func ComposeFoodSteps(steps ...FoodTransformStep) FoodTransformStep {
	return func(foods []models.Food) []models.Food {
		current := CloneFoods(foods)
		for _, step := range steps {
			current = step(current)
		}
		return current
	}
}

// BuildCategoryTree mengelompokkan daftar makanan datar ke dalam struktur kategori bertingkat.
func BuildCategoryTree(foods []models.Food) []models.Category {
	grouped := make(map[string][]models.Food)
	order := make([]string, 0)

	for _, food := range CloneFoods(foods) {
		cat := food.Category
		if cat == "" {
			cat = "Lainnya"
		}
		if _, exists := grouped[cat]; !exists {
			order = append(order, cat)
		}
		grouped[cat] = append(grouped[cat], food)
	}

	children := make([]models.Category, 0, len(order))
	for _, catName := range order {
		children = append(children, models.Category{
			Name:  catName,
			Foods: grouped[catName],
		})
	}

	return []models.Category{
		{
			Name:     "Semua Makanan",
			Children: children,
		},
	}
}

func Recommend(
	target models.NutritionTarget,
	pref models.Preference,
	foods []models.Food,
) ([]models.Recommendation, error) {
	if err := ValidateTarget(target); err != nil {
		return nil, err
	}
	if err := ValidateFoods(foods); err != nil {
		return nil, err
	}

	categoryTree := BuildCategoryTree(foods)
	flattenedFoods := FlattenCategories(categoryTree)

	validNutritionStep := func(items []models.Food) []models.Food {
		return FilterFoods(items, func(food models.Food) bool {
			return food.Calories > 0
		})
	}

	preferenceStep := func(items []models.Food) []models.Food {
		prefFilter := BuildPreferenceFilter(pref)
		return FilterFoods(items, prefFilter)
	}

	filterPipeline := ComposeFoodSteps(validNutritionStep, preferenceStep)
	eligibleFoods := filterPipeline(flattenedFoods)

	if len(eligibleFoods) == 0 {
		return nil, errors.New("tidak ada makanan yang sesuai dengan kriteria dan preferensi pengguna")
	}

	candidates := GenerateMealCandidates(eligibleFoods, target)

	recommendations, err := EvaluateCandidatesWithTarget(candidates, target)
	if err != nil {
		return nil, err
	}

	return recommendations, nil
}