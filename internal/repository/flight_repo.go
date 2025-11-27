package repository

import (
    "airline-system/internal/entity"
    "database/sql"
    "errors"
    "time"
)

var (
    ErrFlightNotFound   = errors.New("flight not found")
    ErrSeatNotAvailable = errors.New("seat not available")
)

type FlightRepository struct {
    db *sql.DB
}

func NewFlightRepository(db *sql.DB) *FlightRepository {
    return &FlightRepository{db: db}
}

func (r *FlightRepository) CreateFlight(flight *entity.Flight) error {
    query := `
        INSERT INTO flights (flight_number, origin, destination, departure_time, 
                           arrival_time, total_seats, available_seats, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id
    `
    
    err := r.db.QueryRow(
        query,
        flight.FlightNumber,
        flight.Origin,
        flight.Destination,
        flight.DepartureTime,
        flight.ArrivalTime,
        flight.TotalSeats,
        flight.AvailableSeats,
        time.Now(),
    ).Scan(&flight.ID)
    
    return err
}

func (r *FlightRepository) GetFlightByID(id int) (*entity.Flight, error) {
    query := `
        SELECT id, flight_number, origin, destination, departure_time, 
               arrival_time, total_seats, available_seats, created_at
        FROM flights WHERE id = $1
    `
    
    var flight entity.Flight
    err := r.db.QueryRow(query, id).Scan(
        &flight.ID,
        &flight.FlightNumber,
        &flight.Origin,
        &flight.Destination,
        &flight.DepartureTime,
        &flight.ArrivalTime,
        &flight.TotalSeats,
        &flight.AvailableSeats,
        &flight.CreatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, ErrFlightNotFound
    }
    if err != nil {
        return nil, err
    }
    
    return &flight, nil
}

func (r *FlightRepository) SearchFlights(origin, destination, date string) ([]*entity.Flight, error) {
    query := `
        SELECT id, flight_number, origin, destination, departure_time, 
               arrival_time, total_seats, available_seats, created_at
        FROM flights 
        WHERE ($1 = '' OR origin = $1)
          AND ($2 = '' OR destination = $2)
          AND ($3 = '' OR DATE(departure_time) = $3::date)
    `
    
    rows, err := r.db.Query(query, origin, destination, date)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var flights []*entity.Flight
    for rows.Next() {
        var flight entity.Flight
        err := rows.Scan(
            &flight.ID,
            &flight.FlightNumber,
            &flight.Origin,
            &flight.Destination,
            &flight.DepartureTime,
            &flight.ArrivalTime,
            &flight.TotalSeats,
            &flight.AvailableSeats,
            &flight.CreatedAt,
        )
        if err != nil {
            return nil, err
        }
        flights = append(flights, &flight)
    }
    
    return flights, nil
}

func (r *FlightRepository) UpdateAvailableSeats(flightID int, change int) error {
    query := `
        UPDATE flights 
        SET available_seats = available_seats + $1
        WHERE id = $2 AND available_seats + $1 >= 0
    `
    
    result, err := r.db.Exec(query, change, flightID)
    if err != nil {
        return err
    }
    
    rows, err := result.RowsAffected()
    if err != nil {
        return err
    }
    
    if rows == 0 {
        return ErrSeatNotAvailable
    }
    
    return nil
}