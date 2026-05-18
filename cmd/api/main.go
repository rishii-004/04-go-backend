package main

import (
	"04-go-ecommerce-monolith/internal/domain"
	"04-go-ecommerce-monolith/internal/handler"
	"04-go-ecommerce-monolith/internal/repository"
	"04-go-ecommerce-monolith/internal/service"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Initialize Database Connection
	// Modify this DSN string with your local PostgreSQL credentials
	dsn := "host=localhost user=postgres password=postgres dbname=ecommerce sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 2. Run AutoMigrations (Creates the 'users' table automatically if it doesn't exist)
	err = db.AutoMigrate(&domain.User{})
	if err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// 3. Dependency Injection (Clean Architecture Wiring)
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// 4. Initialize Gin Router
	r := gin.Default()

	// 5. Define Routes
	api := r.Group("/api/v1")
	{
		api.POST("/auth/register", userHandler.Register)
		api.POST("/auth/login", userHandler.Login)
	}

	// 6. Start Server
	log.Println("Server running on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
