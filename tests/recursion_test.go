package tests

import (
	"testing"

	"pemrograman-fungsional-project/models"
	"pemrograman-fungsional-project/services"
)

func TestFlattenCategories(t *testing.T) {
	categories := []models.Category{
		{
			Name: "Makanan",
			Children: []models.Category{
				{
					Name: "Lauk",
					Foods: []models.Food{
						{Name: "Tempe"},
						{Name: "Telur"},
					},
				},
				{
					Name: "Sayuran",
					Foods: []models.Food{
						{Name: "Bayam"},
					},
				},
			},
		},
	}

	result := services.FlattenCategories(categories)

	if len(result) != 3 {
		t.Fatalf("Seharusnya ada 3 makanan, ditemukan %d", len(result))
	}

	expected := []string{"Tempe", "Telur", "Bayam"}

	for i, food := range result {
		if food.Name != expected[i] {
			t.Errorf(
				"Urutan ke-%d seharusnya %s, ditemukan %s",
				i,
				expected[i],
				food.Name,
			)
		}
	}
}

func TestFlattenCategoriesEmpty(t *testing.T) {
	result := services.FlattenCategories(nil)

	if len(result) != 0 {
		t.Error("Kategori kosong seharusnya menghasilkan daftar makanan kosong")
	}
}
