package service

import (
    "airline-system/internal/entity"
    "airline-system/internal/repository"
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "time"
    
    "github.com/redis/go-redis/v9"
    "github.com/streadway/amqp"
)

type BookingService struct {
    flightRepo  *repository.FlightRepository
    bookingRepo *repository.BookingRepository
    redisClient *redis.Client
    rabbitConn  *amqp.Connection
}

func NewBookingService(
    flightRepo *repository.FlightRepository,
    bookingRepo *repository.BookingRepository,
    redisClient *redis.Client,
    rabbitConn *amqp.Connection,
) *BookingService {
    return &BookingService{
        flightRepo:  flightRepo,
        bookingRepo: bookingRepo,
        redisClient: redisClient,
        rabbitConn:  rabbitConn,
    }
}

func (s *BookingService) SearchFlights(params *entity.FlightSearchParams) ([]*entity.Flight, error) {
    cacheKey := fmt.Sprintf("flights:%s:%s:%s", params.Origin, params.Destination, params.Date)
    ctx := context.Background()
    
    cached, err := s.redisClient.Get(ctx, cacheKey).Result()
    if err == nil {
        var flights []*entity.Flight
        if err := json.Unmarshal([]byte(cached), &flights); err == nil {
            return flights, nil
        }
    }
    
    flights, err := s.flightRepo.SearchFlights(params.Origin, params.Destination, params.Date)
    if err != nil {
        return nil, err
    }
    
    if data, err := json.Marshal(flights); err == nil {
        s.redisClient.Set(ctx, cacheKey, data, 5*time.Minute)
    }
    
    return flights, nil
}

func (s *BookingService) GetFlightDetails(flightID int) (*entity.Flight, []int, error) {
    flight, err := s.flightRepo.GetFlightByID(flightID)
    if err != nil {
        return nil, nil, err
    }
    
    bookedSeats, err := s.bookingRepo.GetBookedSeats(flightID)
    if err != nil {
        return nil, nil, err
    }
    
    return flight, bookedSeats, nil
}

func (s *BookingService) CreateBooking(req *entity.BookingRequest) (*entity.BookingResponse, error) {
    lockKey := fmt.Sprintf("lock:flight:%d:seat:%d", req.FlightID, req.SeatID)
    ctx := context.Background()
    
    lockAcquired, err := s.redisClient.SetNX(ctx, lockKey, "1", 10*time.Second).Result()
    if err != nil {
        return nil, err
    }
    if !lockAcquired {
        return nil, errors.New("could not acquire lock, please try again")
    }
    defer s.redisClient.Del(ctx, lockKey)
    
    available, err := s.bookingRepo.IsSeatAvailable(req.FlightID, req.SeatID)
    if err != nil {
        return nil, err
    }
    if !available {
        return nil, errors.New("seat already booked")
    }
    
    booking := &entity.Booking{
        UserID:   req.UserID,
        FlightID: req.FlightID,
        SeatID:   req.SeatID,
    }
    
    if err := s.bookingRepo.CreateBooking(booking); err != nil {
        return nil, err
    }
    
    if err := s.flightRepo.UpdateAvailableSeats(req.FlightID, -1); err != nil {
        return nil, err
    }
    
    flight, err := s.flightRepo.GetFlightByID(req.FlightID)
    if err != nil {
        return nil, err
    }
    
    bookingEvent := &entity.BookingEvent{
        BookingID:       booking.ID,
        UserID:          booking.UserID,
        FlightID:        booking.FlightID,
        SeatID:          booking.SeatID,
        FlightNumber:    flight.FlightNumber,
        FlightDeparture: flight.DepartureTime.Format(time.RFC3339),
        Origin:          flight.Origin,
        Destination:     flight.Destination,
    }
    
    if err := s.publishBookingEvents(bookingEvent); err != nil {
        return nil, err
    }
    
    s.redisClient.Del(ctx, fmt.Sprintf("flights:%s", flight.Origin))
    s.redisClient.Del(ctx, "flights:all")
    
    return &entity.BookingResponse{
        ID:       booking.ID,
        UserID:   booking.UserID,
        FlightID: booking.FlightID,
        SeatID:   booking.SeatID,
        Status:   booking.Status,
    }, nil
}

func (s *BookingService) CreateFlight(flight *entity.Flight) error {
    flight.AvailableSeats = flight.TotalSeats
    return s.flightRepo.CreateFlight(flight)
}

func (s *BookingService) publishBookingEvents(booking *entity.BookingEvent) error {
    channel, err := s.rabbitConn.Channel()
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
    
    bookingData, err := json.Marshal(booking)
    if err != nil {
        return err
    }
    
    err = channel.Publish(
        "booking_events",
        "booking.confirmed",
        false,
        false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        bookingData,
        },
    )
    if err != nil {
        return err
    }
    
    departureTime, _ := time.Parse(time.RFC3339, booking.FlightDeparture)
    reminderTime := departureTime.Add(-24 * time.Hour)
    delay := time.Until(reminderTime)
    
    if delay > 0 {
        err = channel.Publish(
            "booking_events",
            "checkin.reminder",
            false,
            false,
            amqp.Publishing{
                ContentType: "application/json",
                Body:        bookingData,
                Headers: amqp.Table{
                    "x-delay": int(delay.Milliseconds()),
                },
            },
        )
        if err != nil {
            return err
        }
    }
    
    return nil
}