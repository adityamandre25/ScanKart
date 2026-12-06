package handlers

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/labstack/echo/v4"

	"scankart/middleware"
	"scankart/models"
)

type CartHandler struct {
	db    *sql.DB
	mu    sync.RWMutex
	carts map[int64]map[string]int
}

func NewCartHandler(db *sql.DB) *CartHandler {
	return &CartHandler{
		db:    db,
		carts: make(map[int64]map[string]int),
	}
}

func (h *CartHandler) GetCart(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
	}

	resp, err := h.buildCartResponse(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to load cart"})
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *CartHandler) AddToCart(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
	}

	var req models.AddToCartRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	sku := strings.TrimSpace(req.SKU)
	if sku == "" || req.Quantity <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Valid SKU and quantity (> 0) are required"})
	}

	product, err := h.fetchProduct(c.Request().Context(), sku)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Product not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch product"})
	}

	if product.StockQuantity <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Product is out of stock"})
	}

	h.mu.Lock()
	userCart, exists := h.carts[userID]
	if !exists {
		userCart = make(map[string]int)
		h.carts[userID] = userCart
	}
	newQty := userCart[sku] + req.Quantity
	if newQty > product.StockQuantity {
		h.mu.Unlock()
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Requested quantity exceeds available stock"})
	}
	userCart[sku] = newQty
	h.mu.Unlock()

	resp, err := h.buildCartResponse(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to calculate cart"})
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *CartHandler) UpdateCartItem(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
	}

	sku := strings.TrimSpace(c.Param("sku"))
	if sku == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Product SKU is required"})
	}

	var req models.UpdateCartRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}
	if req.Quantity < 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Quantity cannot be negative"})
	}

	if req.Quantity == 0 {
		h.mu.Lock()
		if userCart, exists := h.carts[userID]; exists {
			delete(userCart, sku)
		}
		h.mu.Unlock()

		resp, err := h.buildCartResponse(c.Request().Context(), userID)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to load cart"})
		}
		return c.JSON(http.StatusOK, resp)
	}

	product, err := h.fetchProduct(c.Request().Context(), sku)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Product not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch product"})
	}

	if req.Quantity > product.StockQuantity {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Requested quantity exceeds available stock"})
	}

	h.mu.Lock()
	userCart, exists := h.carts[userID]
	if !exists {
		userCart = make(map[string]int)
		h.carts[userID] = userCart
	}
	userCart[sku] = req.Quantity
	h.mu.Unlock()

	resp, err := h.buildCartResponse(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to calculate cart"})
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *CartHandler) RemoveCartItem(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
	}

	sku := strings.TrimSpace(c.Param("sku"))
	if sku == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Product SKU is required"})
	}

	h.mu.Lock()
	if userCart, exists := h.carts[userID]; exists {
		delete(userCart, sku)
	}
	h.mu.Unlock()

	resp, err := h.buildCartResponse(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to load cart"})
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *CartHandler) GetCartTotal(c echo.Context) error {
	return h.GetCart(c)
}

func (h *CartHandler) fetchProduct(ctx context.Context, sku string) (models.Product, error) {
	var p models.Product
	err := h.db.QueryRowContext(
		ctx,
		"SELECT id, sku, name, description, image_url, price, stock_quantity FROM products WHERE sku = ?",
		sku,
	).Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.ImageURL, &p.Price, &p.StockQuantity)
	return p, err
}

func (h *CartHandler) buildCartResponse(ctx context.Context, userID int64) (models.CartResponse, error) {
	h.mu.RLock()
	snapshot := make(map[string]int, len(h.carts[userID]))
	for sku, qty := range h.carts[userID] {
		snapshot[sku] = qty
	}
	h.mu.RUnlock()

	skus := make([]string, 0, len(snapshot))
	for sku := range snapshot {
		skus = append(skus, sku)
	}
	sort.Strings(skus)

	items := make([]models.CartItem, 0, len(skus))
	var totalCents int64

	for _, sku := range skus {
		qty := snapshot[sku]
		product, err := h.fetchProduct(ctx, sku)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			return models.CartResponse{}, err
		}

		unitCents := int64(math.Round(product.Price * 100))
		itemCents := unitCents * int64(qty)
		totalCents += itemCents

		items = append(items, models.CartItem{
			SKU:           product.SKU,
			Name:          product.Name,
			ImageURL:      product.ImageURL,
			UnitPrice:     float64(unitCents) / 100,
			Quantity:      qty,
			StockQuantity: product.StockQuantity,
			ItemTotal:     float64(itemCents) / 100,
		})
	}

	return models.CartResponse{
		Items:       items,
		FinalAmount: float64(totalCents) / 100,
	}, nil
}
