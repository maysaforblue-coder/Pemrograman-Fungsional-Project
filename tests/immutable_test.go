package tests

import (
	"reflect"
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func TestCloneFoodsDoesNotChangeOriginal(t *testing.T) {
	original := []models.Food{
		{
			ID:          1,
			Name:        "Telur Rebus",
			Calories:    78,
			Ingredients: []string{"Telur"},
		},
	}

	before := services.CloneFoods(original)

	cloned := services.CloneFoods(original)

	cloned[0].Name = "Telur Goreng"
	cloned[0].Ingredients[0] = "Minyak"

	if !reflect.DeepEqual(original, before) {
		t.Error("Data makanan asli berubah!")
	}

	if original[0].Name != "Telur Rebus" {
		t.Error("Nama makanan asli seharusnya tetap")
	}
}
