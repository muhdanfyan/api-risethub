package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/muhdanfyan/api-risethub/internal/config"
	"github.com/muhdanfyan/api-risethub/internal/database"
	"github.com/muhdanfyan/api-risethub/internal/models"
	"github.com/muhdanfyan/api-risethub/internal/routes"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Set Gin mode
	gin.SetMode(cfg.Server.GinMode)

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}

	// Auto migrate
	log.Println("📦 Running database migrations...")
	if err := database.AutoMigrate(
		&models.User{},
		&models.Course{},
		&models.CourseCurriculum{},
		&models.Enrollment{},
		&models.ResearchLocation{},
		&models.ResearchPermit{},
		&models.Testimonial{},
	); err != nil {
		log.Fatal("❌ Failed to run migrations:", err)
	}
	log.Println("✅ Database migrations completed")

	// Setup router
	r := gin.Default()
	routes.Setup(r, cfg)

	// Start server
	log.Printf("🚀 Server starting on http://localhost:%s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}
