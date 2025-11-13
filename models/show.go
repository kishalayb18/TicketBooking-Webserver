package models

import "time"

// Show represents a movie or event at a particular time
type Show struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	ShowTime       time.Time `json:"show_time"`
	AvailableSeats int       `json:"available_seats"`
	PriceRegular   int       `json:"price_regular"`
	PricePremium   int       `json:"price_premium"`
	PriceVIP       int       `json:"price_vip"`
}
