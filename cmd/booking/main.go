package main

import (
    "airline-system/internal/delivery/http"
    "airline-system/internal/repository"
    "airline-system/internal/service"
    "context"
    "log"
    "os"
    
    "github.com/gin-gonic/gin"
    "github.com/redis/go-redis/v9"
    "github.com/streadway/amqp"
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
    
    // Redis
    redisClient := redis.NewClient(&redis.Options{
        Addr:     getEnv("REDIS_HOST", "localhost") + ":" + getEnv("REDIS_PORT", "6379"),
        Password: "",
        DB:       0,
    })
    defer redisClient.Close()
    
    // Test Redis connection
    ctx := context.Background()
    if err := redisClient.Ping(ctx).Err(); err != nil {
        log.Fatal("Failed to connect to Redis:", err)
    }
    log.Println("✅ Redis connected successfully")
    
    // RabbitMQ
    rabbitConn, err := amqp.Dial(getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"))
    if err != nil {
        log.Fatal("Failed to connect to RabbitMQ:", err)
    }
    defer rabbitConn.Close()
    log.Println("✅ RabbitMQ connected successfully")
    
    // Repositories
    flightRepo := repository.NewFlightRepository(db)
    bookingRepo := repository.NewBookingRepository(db)
    
    // Services
    bookingService := service.NewBookingService(flightRepo, bookingRepo, redisClient, rabbitConn)
    
    // Handlers
    bookingHandler := http.NewBookingHandler(bookingService)
    authHandler := http.NewAuthHandler(nil) // For middleware only
    
    // Router
    router := gin.Default()
    
    // Public routes
    router.GET("/flights", bookingHandler.SearchFlights)
    router.GET("/flights/:id", bookingHandler.GetFlight)
    
    // Protected routes
    auth := router.Group("/")
    auth.Use(authHandler.AuthMiddleware())
    {
        auth.POST("/bookings", bookingHandler.CreateBooking)
    }
    
    // Internal routes (for auth service)
    internal := router.Group("/internal")
    {
        internal.POST("/flights", bookingHandler.CreateFlight)
    }
    
    port := getEnv("PORT", "8002")
    log.Printf("Booking service starting on port %s", port)
    log.Fatal(router.Run(":" + port))
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}