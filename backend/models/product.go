package models

type Product struct {
	ID            int64   `json:"id"`
	SKU           string  `json:"sku"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	ImageURL      string  `json:"image_url"`
	Price         float64 `json:"price"`
	StockQuantity int     `json:"stock_quantity"`
}

type AddToCartRequest struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

type UpdateCartRequest struct {
	Quantity int `json:"quantity"`
}

type CartItem struct {
	SKU           string  `json:"sku"`
	Name          string  `json:"name"`
	ImageURL      string  `json:"image_url"`
	UnitPrice     float64 `json:"unit_price"`
	Quantity      int     `json:"quantity"`
	StockQuantity int     `json:"stock_quantity"`
	ItemTotal     float64 `json:"item_total"`
}

type CartResponse struct {
	Items       []CartItem `json:"items"`
	FinalAmount float64    `json:"final_amount"`
}
