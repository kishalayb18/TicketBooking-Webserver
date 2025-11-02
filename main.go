package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Show struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	AvailableSeats int    `json:"available_seats"`
}

// sample data
var shows = []Show{
	{ID: 1, Name: "Movie A", AvailableSeats: 30},
	{ID: 2, Name: "Concert B", AvailableSeats: 50},
}

// handler for /shows
func getShowsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(shows)
}

func main() {
	http.HandleFunc("/shows", getShowsHandler)

	log.Println("🎬 Server running on http://localhost:8080 ...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
