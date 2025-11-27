package main

import (
    "airline-system/internal/delivery/http"
    "airline-system/internal/repository"
    "airline-system/internal/service"
    "log"
    "os"
    
    "github.com/gin-gonic/gin"
)

func main() {
    // Database
    db, err := repository.NewDB(
        getEnv("DB_HOST", "localhost"),
        getEnv("DB_PORT", "5432"),
        getEnv("DB_USER", "admin"),
        getEnv("DB_PASSWORD", "password"),
        getEnv("DB_NAME", "airline"),
    )
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer db.Close()
    
    // Repositories
    userRepo := repository.NewUserRepository(db)
    
    // Services
    authService := service.NewAuthService(userRepo, getEnv("JWT_SECRET", "secret"))
    
    // Handlers
    authHandler := http.NewAuthHandler(authService)
    
    // Router
    router := gin.Default()
    
    // Public routes
    router.POST("/register", authHandler.Register)
    router.POST("/login", authHandler.Login)
    
    // Protected routes
    auth := router.Group("/")
    auth.Use(authHandler.AuthMiddleware())
    {
        auth.GET("/profile", authHandler.GetProfile)
        auth.PUT("/profile", authHandler.UpdateProfile)
    }
    
    // Admin routes
    admin := router.Group("/admin")
    admin.Use(authHandler.AuthMiddleware(), authHandler.AdminMiddleware())
    {
        admin.POST("/flights", authHandler.CreateFlight)
    }
    
    port := getEnv("PORT", "8001")
    log.Printf("Auth service starting on port %s", port)
    log.Fatal(router.Run(":" + port))
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}