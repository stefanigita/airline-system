package repository

import (
    "airline-system/internal/entity"
    "database/sql"
    "time"
)

type BookingRepository struct {
    db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
    return &BookingRepository{db: db}
}

func (r *BookingRepository) CreateBooking(booking *entity.Booking) error {
    query := `
        INSERT INTO bookings (user_id, flight_id, seat_id, status, created_at)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id
    `
    
    err := r.db.QueryRow(
        query,
        booking.UserID,
        booking.FlightID,
        booking.SeatID,
        "confirmed",
        time.Now(),
    ).Scan(&booking.ID)
    
    return err
}

func (r *BookingRepository) GetBookedSeats(flightID int) ([]int, error) {
    query := `
        SELECT seat_id FROM bookings 
        WHERE flight_id = $1 AND status = 'confirmed'
    `
    
    rows, err := r.db.Query(query, flightID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var seatIDs []int
    for rows.Next() {
        var seatID int
        if err := rows.Scan(&seatID); err != nil {
            return nil, err
        }
        seatIDs = append(seatIDs, seatID)
    }
    
    return seatIDs, nil
}

func (r *BookingRepository) IsSeatAvailable(flightID, seatID int) (bool, error) {
    query := `
        SELECT COUNT(*) FROM bookings 
        WHERE flight_id = $1 AND seat_id = $2 AND status = 'confirmed'
    `
    
    var count int
    err := r.db.QueryRow(query, flightID, seatID).Scan(&count)
    if err != nil {
        return false, err
    }
    
    return count == 0, nil
}