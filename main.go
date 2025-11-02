package main

import (
	db "TICKETBOOKING-WEBSERVER/database"
	handlers "TICKETBOOKING-WEBSERVER/handlers"
	"log"
	"net/http"
)

func main() {
	db.Init()
	defer db.DB.Close()

	http.HandleFunc("/shows", handlers.GetShowsHandler)

	log.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
