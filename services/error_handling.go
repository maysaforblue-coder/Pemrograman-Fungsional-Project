package services

import (
	"errors"
	"fmt"
	"strings"

	"pemrograman-fungsional-project/models"
)

func ValidateTarget(target models.NutritionTarget) error {
	if target.Calories <= 0 {
		return errors.New("target kalori harus lebih dari 0 kkal")
	}
	if target.Protein < 0 {
		return errors.New("target protein tidak boleh bernilai negatif")
	}
	if target.Carbs < 0 {
		return errors.New("target karbohidrat tidak boleh bernilai negatif")
	}
	if target.Fat < 0 {
		return errors.New("target lemak tidak boleh bernilai negatif")
	}
	if target.Protein == 0 && target.Carbs == 0 && target.Fat == 0 {
		return errors.New("minimal salah satu target makronutrisi (protein, karbohidrat, atau lemak) harus lebih dari 0")
	}
	return nil
}

func ValidateFoods(foods []models.Food) error {
	if len(foods) == 0 {
		return errors.New("daftar makanan tidak boleh kosong")
	}

	for _, food := range foods {
		if strings.TrimSpace(food.Name) == "" {
			return fmt.Errorf("makanan dengan ID %d tidak memiliki nama", food.ID)
		}
		if food.Calories < 0 || food.Protein < 0 || food.Carbs < 0 || food.Fat < 0 {
			return fmt.Errorf("nilai nutrisi pada makanan %q tidak boleh negatif", food.Name)
		}
	}

	return nil
}

func ValidateMealPlan(plan models.MealPlan) error {
	totalItems := len(plan.Breakfast.Foods) + len(plan.Lunch.Foods) + len(plan.Dinner.Foods)
	if totalItems == 0 {
		return fmt.Errorf("kandidat menu %q tidak memiliki daftar makanan", plan.Name)
	}
	if plan.Total.Calories <= 0 {
		return fmt.Errorf("total kalori pada %q tidak valid", plan.Name)
	}
	return nil
}