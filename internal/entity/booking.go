package entity

import "time"

type Booking struct {
    ID        int       `json:"id" db:"id"`
    UserID    int       `json:"user_id" db:"user_id"`
    FlightID  int       `json:"flight_id" db:"flight_id"`
    SeatID    int       `json:"seat_id" db:"seat_id"`
    Status    string    `json:"status" db:"status"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type BookingRequest struct {
    FlightID int `json:"flight_id" binding:"required"`
    SeatID   int `json:"seat_id" binding:"required"`
    UserID   int `json:"user_id" binding:"required"`
}

type BookingResponse struct {
    ID       int    `json:"id"`
    UserID   int    `json:"user_id"`
    FlightID int    `json:"flight_id"`
    SeatID   int    `json:"seat_id"`
    Status   string `json:"status"`
}

type BookingEvent struct {
    BookingID       int    `json:"booking_id"`
    UserID          int    `json:"user_id"`
    FlightID        int    `json:"flight_id"`
    SeatID          int    `json:"seat_id"`
    FlightNumber    string `json:"flight_number"`
    FlightDeparture string `json:"flight_departure"`
    Origin          string `json:"origin"`
    Destination     string `json:"destination"`
}