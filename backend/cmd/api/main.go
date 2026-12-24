package main

import (
	"log"

	"careerpilot/backend/internal/ai"
	"careerpilot/backend/internal/api"
	"careerpilot/backend/internal/config"
	"careerpilot/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.Application{}); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	server := api.New(db, ai.NewClient(cfg.OllamaURL, cfg.OllamaModel), cfg.JWTSecret)
	httpServer := api.HTTPServer(cfg.Address, server.Router())
	log.Printf("CareerPilot API listening on %s", cfg.Address)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
