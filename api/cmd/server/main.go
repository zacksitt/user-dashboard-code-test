package main

import (
	"log"

	"github.com/joho/godotenv"

	"user-dashboard/api/internal/app"
	"user-dashboard/api/internal/platform/config"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("app: %v", err)
	}

	if err := application.Run(); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
}
