package http

import (
    "airline-system/internal/entity"
    "airline-system/internal/service"
    "net/http"
    "strconv"
    
    "github.com/gin-gonic/gin"
)

type BookingHandler struct {
    bookingService *service.BookingService
}

func NewBookingHandler(bookingService *service.BookingService) *BookingHandler {
    return &BookingHandler{bookingService: bookingService}
}

func (h *BookingHandler) SearchFlights(c *gin.Context) {
    var params entity.FlightSearchParams
    if err := c.ShouldBindQuery(&params); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    flights, err := h.bookingService.SearchFlights(&params)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, flights)
}

func (h *BookingHandler) GetFlight(c *gin.Context) {
    flightID, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid flight ID"})
        return
    }
    
    flight, bookedSeats, err := h.bookingService.GetFlightDetails(flightID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "flight not found"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "flight":      flight,
        "booked_seats": bookedSeats,
    })
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
    var req entity.BookingRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    userID, exists := c.Get("userID")
    if exists {
        req.UserID = userID.(int)
    }
    
    booking, err := h.bookingService.CreateBooking(&req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, booking)
}

func (h *BookingHandler) CreateFlight(c *gin.Context) {
    var req entity.FlightCreateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    flight := &entity.Flight{
        FlightNumber:  req.FlightNumber,
        Origin:        req.Origin,
        Destination:   req.Destination,
        DepartureTime: req.DepartureTime,
        ArrivalTime:   req.ArrivalTime,
        TotalSeats:    req.TotalSeats,
    }
    
    if err := h.bookingService.CreateFlight(flight); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{
        "message": "Flight created successfully",
        "flight_id": flight.ID,
    })
}