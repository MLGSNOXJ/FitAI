package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/MLGSNOXJ/FitAI/config"
	"github.com/MLGSNOXJ/FitAI/internal/auth"
	"github.com/MLGSNOXJ/FitAI/internal/db"
)

func main() {
	cfg := config.Load()

	log.Println("=== CONFIG ===")
	log.Println("DBHost:", cfg.DBHost)
	log.Println("DBPort:", cfg.DBPort)
	log.Println("DBUser:", cfg.DBUser)
	log.Println("DBName:", cfg.DBName)
	log.Println("==============")

	database := db.Connect(cfg)
	defer database.Close()

	db.Migrate(database)

	authService := auth.NewService(database, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService)

	r := gin.Default()

	api := r.Group("/api")
	{
		authRoutes := api.Group("/auth")
		{
			authRoutes.POST("/register", authHandler.Register)
			authRoutes.POST("/login", authHandler.Login)
		}
	}

	log.Printf("Server running on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
