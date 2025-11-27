package entity

import "time"

type Flight struct {
    ID            int       `json:"id" db:"id"`
    FlightNumber  string    `json:"flight_number" db:"flight_number"`
    Origin        string    `json:"origin" db:"origin"`
    Destination   string    `json:"destination" db:"destination"`
    DepartureTime time.Time `json:"departure_time" db:"departure_time"`
    ArrivalTime   time.Time `json:"arrival_time" db:"arrival_time"`
    TotalSeats    int       `json:"total_seats" db:"total_seats"`
    AvailableSeats int      `json:"available_seats" db:"available_seats"`
    CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type FlightCreateRequest struct {
    FlightNumber  string    `json:"flight_number" binding:"required"`
    Origin        string    `json:"origin" binding:"required"`
    Destination   string    `json:"destination" binding:"required"`
    DepartureTime time.Time `json:"departure_time" binding:"required"`
    ArrivalTime   time.Time `json:"arrival_time" binding:"required"`
    TotalSeats    int       `json:"total_seats" binding:"required,min=1"`
}

type FlightSearchParams struct {
    Origin      string `form:"origin"`
    Destination string `form:"destination"`
    Date        string `form:"date"`
}