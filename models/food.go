package models

type Food struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Calories    float64  `json:"calories"`
	Protein     float64  `json:"protein"`
	Carbs       float64  `json:"carbs"`
	Fat         float64  `json:"fat"`
	WeightGram  float64  `json:"weight_gram"`
	TKPICode    string   `json:"tkpi_code"`
	TKPIPage    int      `json:"tkpi_page"`
	Source      string   `json:"source"`
	Ingredients []string `json:"ingredients,omitempty"`
}
