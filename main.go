package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/kishalayb18/TicketBooking-Webserver/config"
	db "github.com/kishalayb18/TicketBooking-Webserver/database"
	"github.com/kishalayb18/TicketBooking-Webserver/handlers"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()
	database := db.Connect(cfg)
	defer database.Close()

	// routes
	http.HandleFunc("/shows", handlers.GetShowsHandler(database))
	http.HandleFunc("/book", handlers.BookTicketHandler(database))
	http.HandleFunc("/bookings", handlers.GetUserBookingsHandler(database))
	http.HandleFunc("/cancel", handlers.CancelBookingHandler(database))
	// http.HandleFunc("/payment", handlers.ProcessPaymentHandler(database))

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server listening on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
