package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"scankart/models"
)

type ProductHandler struct {
	db *sql.DB
}

func NewProductHandler(db *sql.DB) *ProductHandler {
	return &ProductHandler{db: db}
}

func (h *ProductHandler) GetBySKU(c echo.Context) error {
	sku := strings.TrimSpace(c.Param("sku"))
	if sku == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Product SKU is required"})
	}

	var product models.Product
	err := h.db.QueryRowContext(
		c.Request().Context(),
		"SELECT id, sku, name, description, image_url, price, stock_quantity FROM products WHERE sku = ?",
		sku,
	).Scan(
		&product.ID,
		&product.SKU,
		&product.Name,
		&product.Description,
		&product.ImageURL,
		&product.Price,
		&product.StockQuantity,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Product not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch product"})
	}

	return c.JSON(http.StatusOK, product)
}
