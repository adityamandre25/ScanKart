package routes

import (
	"net/http"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"scankart/config"
	"scankart/handlers"
	"scankart/middleware"
)

func Register(
	e *echo.Echo,
	cfg config.Config,
	sessions *middleware.SessionManager,
	authHandler *handlers.AuthHandler,
	productHandler *handlers.ProductHandler,
	cartHandler *handlers.CartHandler,
) {
	e.Use(echomw.Logger())
	e.Use(echomw.Recover())
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		AllowCredentials: true,
	}))

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.POST("/auth/signup", authHandler.Signup)
	e.POST("/auth/login", authHandler.Login)
	e.POST("/auth/logout", authHandler.Logout)

	api := e.Group("/api", sessions.RequireAuth)
	api.GET("/me", authHandler.Me)
	api.GET("/products/:sku", productHandler.GetBySKU)
	api.GET("/cart", cartHandler.GetCart)
	api.POST("/cart/add", cartHandler.AddToCart)
	api.PATCH("/cart/:sku", cartHandler.UpdateCartItem)
	api.DELETE("/cart/:sku", cartHandler.RemoveCartItem)
	api.GET("/cart/total", cartHandler.GetCartTotal)
}
