package rabbitmq

import (
    "airline-system/internal/service"
    "log"
    
    "github.com/streadway/amqp"
)

type Consumer struct {
    notificationService *service.NotificationService
}

func NewConsumer(notificationService *service.NotificationService) *Consumer {
    return &Consumer{notificationService: notificationService}
}

func (c *Consumer) Start(rabbitURL string) error {
    conn, err := amqp.Dial(rabbitURL)
    if err != nil {
        return err
    }
    defer conn.Close()
    
    channel, err := conn.Channel()
    if err != nil {
        return err
    }
    defer channel.Close()
    
    err = channel.ExchangeDeclare(
        "booking_events",
        "direct",
        true,
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    // Booking confirmed queue
    _, err = channel.QueueDeclare(
        "booking_confirmed_queue",
        true,
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    // Check-in reminder queue
    _, err = channel.QueueDeclare(
        "checkin_reminder_queue",
        true,
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    err = channel.QueueBind(
        "booking_confirmed_queue",
        "booking.confirmed",
        "booking_events",
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    err = channel.QueueBind(
        "checkin_reminder_queue",
        "checkin.reminder",
        "booking_events",
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    bookingMsgs, err := channel.Consume(
        "booking_confirmed_queue",
        "",
        true,
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    reminderMsgs, err := channel.Consume(
        "checkin_reminder_queue",
        "",
        true,
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return err
    }
    
    log.Println("🚀 Notification Service started. Waiting for messages...")
    
    forever := make(chan bool)
    
    go func() {
        for msg := range bookingMsgs {
            log.Printf("Received booking confirmation message")
            if err := c.notificationService.HandleMessage(msg.Body, msg.RoutingKey); err != nil {
                log.Printf("Error processing message: %v", err)
            }
        }
    }()
    
    go func() {
        for msg := range reminderMsgs {
            log.Printf("Received check-in reminder message")
            if err := c.notificationService.HandleMessage(msg.Body, msg.RoutingKey); err != nil {
                log.Printf("Error processing message: %v", err)
            }
        }
    }()
    
    <-forever
    return nil
}