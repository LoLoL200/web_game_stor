package base

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	Sale        bool    `json:"sale"`
	Quantity    int     `json:"quantity"`
}

var Products = []Product{
	{
		ID:          1,
		Name:        "FIFA 2026",
		Price:       2499.99,
		Description: "Football game",
		Sale:        false,
		Quantity:    15,
	},
}
