package db

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/kishalayb18/TicketBooking-Webserver/config"
)

func Connect(cfg config.Config) *sql.DB {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("failed to open db:", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("db ping failed:", err)
	}
	log.Println("Connected to Postgres")
	return db
}
