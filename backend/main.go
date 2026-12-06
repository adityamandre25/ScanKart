package main

import (
	"context"
	_ "embed"
	"log"
	"time"

	"github.com/labstack/echo/v4"

	"scankart/config"
	"scankart/database"
	"scankart/handlers"
	"scankart/middleware"
	"scankart/routes"
)

//go:embed schema.sql
var schemaSQL string

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.DatabasePath, schemaSQL)
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("error closing database: %v", err)
		}
	}()

	sessions := middleware.NewSessionManager(cfg.SessionSecret, cfg.CookieSecure)
	authHandler := handlers.NewAuthHandler(db, sessions)
	productHandler := handlers.NewProductHandler(db)
	cartHandler := handlers.NewCartHandler(db)

	e := echo.New()
	e.HideBanner = true
	routes.Register(e, cfg, sessions, authHandler, productHandler, cartHandler)

	log.Printf("ScanKart backend listening on :%s", cfg.Port)
	if err := e.Start(":" + cfg.Port); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
