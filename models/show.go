package models

import (
	"database/sql"
)

type Show struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	AvailableSeats int    `json:"available_seats"`
}

func GetAllShows(db *sql.DB) ([]Show, error) {
	rows, err := db.Query("SELECT id, name, available_seats FROM shows")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shows []Show
	for rows.Next() {
		var s Show
		if err := rows.Scan(&s.ID, &s.Name, &s.AvailableSeats); err != nil {
			return nil, err
		}
		shows = append(shows, s)
	}
	return shows, nil
}
