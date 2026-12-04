package services

import (
	"encoding/json"
	"os"

	"pemrograman-fungsional-project/models"
)

func LoadFoods(filePath string) ([]models.Food, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var foods []models.Food

	err = json.Unmarshal(data, &foods)
	if err != nil {
		return nil, err
	}

	return foods, nil
}
