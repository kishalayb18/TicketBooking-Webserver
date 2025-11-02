package handlers

import (
	"encoding/json"
	"net/http"

	db "TICKETBOOKING-WEBSERVER/database"
	models "TICKETBOOKING-WEBSERVER/models"
)

func GetShowsHandler(w http.ResponseWriter, r *http.Request) {
	shows, err := models.GetAllShows(db.DB)
	if err != nil {
		http.Error(w, "Failed to fetch shows", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(shows)
}
