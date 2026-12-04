package services

import (
	"errors"
	"math"

	"pemrograman-fungsional-project/models"
)

type candidateEvalResult struct {
	index int
	rec   models.Recommendation
	err   error
}

func cloneMealPlan(plan models.MealPlan) models.MealPlan {
	return models.MealPlan{
		Name: plan.Name,
		Breakfast: models.Meal{
			Name:  plan.Breakfast.Name,
			Foods: CloneFoods(plan.Breakfast.Foods),
			Total: plan.Breakfast.Total,
		},
		Lunch: models.Meal{
			Name:  plan.Lunch.Name,
			Foods: CloneFoods(plan.Lunch.Foods),
			Total: plan.Lunch.Total,
		},
		Dinner: models.Meal{
			Name:  plan.Dinner.Name,
			Foods: CloneFoods(plan.Dinner.Foods),
			Total: plan.Dinner.Total,
		},
		Total: plan.Total,
	}
}

func evaluateSingleCandidate(plan models.MealPlan, target *models.NutritionTarget) (models.Recommendation, error) {
	if err := ValidateMealPlan(plan); err != nil {
		return models.Recommendation{}, err
	}

	allFoods := make([]models.Food, 0, len(plan.Breakfast.Foods)+len(plan.Lunch.Foods)+len(plan.Dinner.Foods))
	allFoods = append(allFoods, plan.Breakfast.Foods...)
	allFoods = append(allFoods, plan.Lunch.Foods...)
	allFoods = append(allFoods, plan.Dinner.Foods...)

	actual := ReduceNutrition(allFoods)
	plan.Total = actual

	if target == nil {
		mealCount := 0
		if len(plan.Breakfast.Foods) > 0 {
			mealCount++
		}
		if len(plan.Lunch.Foods) > 0 {
			mealCount++
		}
		if len(plan.Dinner.Foods) > 0 {
			mealCount++
		}

		score := math.Round((float64(mealCount)/3.0)*10000) / 100
		status := "Layak"
		if mealCount < 3 {
			status = "Kurang Lengkap"
		}

		return models.Recommendation{
			Plan: plan,
			Comparison: models.NutritionComparison{
				Actual: actual,
			},
			Score:  score,
			Status: status,
		}, nil
	}

	comp := CompareNutrition(actual, *target)
	diffRatio := math.Abs(target.Calories-actual.Calories) / target.Calories
	score := math.Max(0, 100*(1-diffRatio))
	score = math.Round(score*100) / 100

	status := "Perlu Penyesuaian"
	if score >= 80 {
		status = "Sangat Sesuai"
	} else if score >= 60 {
		status = "Cukup Sesuai"
	}

	return models.Recommendation{
		Plan:       plan,
		Comparison: comp,
		Score:      score,
		Status:     status,
	}, nil
}

func EvaluateCandidates(candidates []models.MealPlan) ([]models.Recommendation, error) {
	return evaluateCandidatesConcurrent(candidates, nil)
}

func EvaluateCandidatesWithTarget(candidates []models.MealPlan, target models.NutritionTarget) ([]models.Recommendation, error) {
	if err := ValidateTarget(target); err != nil {
		return nil, err
	}
	targetCopy := target
	return evaluateCandidatesConcurrent(candidates, &targetCopy)
}

func evaluateCandidatesConcurrent(candidates []models.MealPlan, target *models.NutritionTarget) ([]models.Recommendation, error) {
	if len(candidates) == 0 {
		return nil, errors.New("tidak ada kandidat menu untuk dievaluasi")
	}

	resultCh := make(chan candidateEvalResult, len(candidates))

	for i, candidate := range candidates {
		idx := i
		planCopy := cloneMealPlan(candidate)

		go func() {
			rec, err := evaluateSingleCandidate(planCopy, target)
			resultCh <- candidateEvalResult{
				index: idx,
				rec:   rec,
				err:   err,
			}
		}()
	}

	results := make([]models.Recommendation, len(candidates))
	var firstErr error

	for range candidates {
		res := <-resultCh
		if res.err != nil && firstErr == nil {
			firstErr = res.err
			continue
		}
		results[res.index] = res.rec
	}

	if firstErr != nil {
		return nil, firstErr
	}

	return results, nil
}