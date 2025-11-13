package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/kishalayb18/TicketBooking-Webserver/models"
)

func GetShowsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		format := r.URL.Query().Get("format")
		rows, err := db.Query("SELECT id, name, show_time, available_seats, price_regular, price_premium, price_vip FROM shows ORDER BY id")
		if err != nil {
			http.Error(w, "failed to query shows", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var shows []models.Show
		for rows.Next() {
			var s models.Show
			var ts time.Time
			if err := rows.Scan(&s.ID, &s.Name, &ts, &s.AvailableSeats, &s.PriceRegular, &s.PricePremium, &s.PriceVIP); err != nil {
				http.Error(w, "row scan error", http.StatusInternalServerError)
				return
			}
			s.ShowTime = ts
			shows = append(shows, s)
		}

		if format == "json" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(shows)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		for _, s := range shows {
			status := fmt.Sprintf("(%d seats)", s.AvailableSeats)
			if s.AvailableSeats == 0 {
				status = "(FULL)"
			}
			fmt.Fprintf(w, "%s - %s %s\n", s.Name, s.ShowTime.Format("2006-01-02 15:04"), status)
		}
	}
}
