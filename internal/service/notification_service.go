package service

import (
	"airline-system/internal/entity"
	"encoding/json"
	"log"
)

type NotificationService struct{}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

func (s *NotificationService) ProcessBookingConfirmation(booking *entity.BookingEvent) {
	log.Printf("📧 Sending confirmation email for booking %d", booking.BookingID)
	log.Printf("   User: %d, Flight: %s", booking.UserID, booking.FlightNumber)
	log.Printf("   From: %s To: %s", booking.Origin, booking.Destination)
	log.Printf("   Seat: %d, Departure: %s", booking.SeatID, booking.FlightDeparture)
	log.Printf("   ✅ Email sent successfully!")
}

func (s *NotificationService) ProcessCheckinReminder(booking *entity.BookingEvent) {
	log.Printf("⏰ Sending check-in reminder for booking %d", booking.BookingID)
	log.Printf("   User: %d, Flight: %s", booking.UserID, booking.FlightNumber)
	log.Printf("   Departure: %s", booking.FlightDeparture)
	log.Printf("   Time to check-in for your flight!")
	log.Printf("   ✅ Reminder sent successfully!")
}

func (s *NotificationService) HandleMessage(body []byte, routingKey string) error {
	var booking entity.BookingEvent
	if err := json.Unmarshal(body, &booking); err != nil {
		return err
	}

	switch routingKey {
	case "booking.confirmed":
		s.ProcessBookingConfirmation(&booking)
	case "checkin.reminder":
		s.ProcessCheckinReminder(&booking)
	default:
		log.Printf("Unknown routing key: %s", routingKey)
	}

	return nil
}
