package models

import "time"

// Booking represents a user's booking
type Booking struct {
	ID           int       `json:"id"`
	ShowID       int       `json:"show_id"`
	TicketNumber string    `json:"ticket_number"`
	UserEmail    string    `json:"user_email"`
	SeatType     string    `json:"seat_type"`
	SeatsBooked  int       `json:"seats_booked"`
	PriceEach    int       `json:"price_each"`
	TotalPrice   int       `json:"total_price"`
	Status       string    `json:"status"`
	BookedAt     time.Time `json:"booked_at"`
}
