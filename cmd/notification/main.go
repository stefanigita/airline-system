package main

import (
    "airline-system/internal/delivery/rabbitmq"
    "airline-system/internal/service"
    "log"
    "os"
)

func main() {
    notificationService := service.NewNotificationService()
    consumer := rabbitmq.NewConsumer(notificationService)
    
    rabbitURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
    
    if err := consumer.Start(rabbitURL); err != nil {
        log.Fatal("Failed to start consumer:", err)
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}