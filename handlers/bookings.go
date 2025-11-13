package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/kishalayb18/TicketBooking-Webserver/utils"
)

// Booking structure for responses
type Booking struct {
	ID           int       `json:"id"`
	ShowName     string    `json:"show_name"`
	TicketNumber string    `json:"ticket_number"`
	SeatsBooked  int       `json:"seats_booked"`
	BookingDate  time.Time `json:"booking_date"`
	Status       string    `json:"status"`
	Price        float64   `json:"price"`
	UserEmail    string    `json:"user_email"`
}

// =======================
// POST /book
// =======================
func BookTicketHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type BookingRequest struct {
			ShowName string  `json:"show_name"`
			Email    string  `json:"email"`
			Seats    int     `json:"seats"`
			Price    float64 `json:"price"`
		}
		var req BookingRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		var showID, available int
		err := db.QueryRow(`SELECT id, available_seats FROM shows WHERE name=$1`, req.ShowName).Scan(&showID, &available)
		if err == sql.ErrNoRows {
			http.Error(w, "Show not found", http.StatusNotFound)
			return
		} else if err != nil {
			http.Error(w, "Error fetching show", http.StatusInternalServerError)
			return
		}

		if available < req.Seats {
			http.Error(w, "Not enough seats available", http.StatusConflict)
			return
		}

		// Generate ticket number
		ticketNumber := utils.GenerateTicketNumber(showID, time.Now())

		// Insert booking
		_, err = db.Exec(`
			INSERT INTO bookings (show_id, user_email, ticket_number, seats_booked, booking_date, status, price)
			VALUES ($1, $2, $3, $4, $5, 'confirmed', $6)
		`, showID, req.Email, ticketNumber, req.Seats, time.Now(), req.Price)
		if err != nil {
			http.Error(w, "Booking failed", http.StatusInternalServerError)
			return
		}

		// Update seats
		_, err = db.Exec(`UPDATE shows SET available_seats = available_seats - $1 WHERE id=$2`, req.Seats, showID)
		if err != nil {
			log.Println("Warning: failed to update seat count:", err)
		}

		// Send email (dummy)
		// utils.SendConfirmationEmail(req.Email, req.ShowName, ticketNumber)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message":       "Booking successful",
			"ticket_number": ticketNumber,
		})
	}
}

// GET /bookings
func GetUserBookingsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email := r.URL.Query().Get("email")
		if email == "" {
			http.Error(w, "Email is required", http.StatusBadRequest)
			return
		}

		rows, err := db.Query(`
			SELECT b.id, s.name, b.ticket_number, b.seats_booked, b.booking_date, b.status, b.price, b.user_email
			FROM bookings b
			JOIN shows s ON b.show_id = s.id
			WHERE b.user_email = $1
		`, email)
		if err != nil {
			http.Error(w, "Failed to fetch bookings", http.StatusInternalServerError)
			log.Println("DB query error:", err)
			return
		}
		defer rows.Close()

		var bookings []Booking
		for rows.Next() {
			var bk Booking
			if err := rows.Scan(&bk.ID, &bk.ShowName, &bk.TicketNumber, &bk.SeatsBooked, &bk.BookingDate, &bk.Status, &bk.Price, &bk.UserEmail); err != nil {
				log.Println("Row scan error:", err)
				continue
			}
			bookings = append(bookings, bk)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(bookings)
	}
}

// =======================
// POST /cancel
// =======================
func CancelBookingHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type CancelRequest struct {
			TicketNumber string `json:"ticket_number"`
			Email        string `json:"email"`
		}
		var req CancelRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.TicketNumber == "" || req.Email == "" {
			http.Error(w, "ticket_number and email are required", http.StatusBadRequest)
			return
		}

		var bookingTime time.Time
		err := db.QueryRow(`SELECT booking_date FROM bookings WHERE ticket_number=$1 AND user_email=$2`, req.TicketNumber, req.Email).Scan(&bookingTime)
		if err == sql.ErrNoRows {
			http.Error(w, "Booking not found", http.StatusNotFound)
			return
		} else if err != nil {
			http.Error(w, "Error checking booking", http.StatusInternalServerError)
			return
		}

		// Check if cancellation is within 12 hours
		if time.Until(bookingTime) < 12*time.Hour {
			http.Error(w, "Cancellations must be made at least 12 hours before showtime", http.StatusForbidden)
			return
		}

		_, err = db.Exec(`UPDATE bookings SET status='cancelled' WHERE ticket_number=$1 AND user_email=$2`, req.TicketNumber, req.Email)
		if err != nil {
			http.Error(w, "Failed to cancel booking", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Booking cancelled successfully",
			"ticket":  req.TicketNumber,
		})
	}
}
