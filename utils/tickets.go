package utils

import (
	"fmt"
	"math/rand"
	"time"
)

func GenerateTicketNumber(showID int, t time.Time) string {
	// format: TCK-<YYMMDDHHMM>-<SHOW_ID>-<RANDOM3>
	ts := t.Format("0601021504") // YYMMDDHHMM
	rand.Seed(time.Now().UnixNano())
	r := rand.Intn(900) + 100 // 100..999
	return fmt.Sprintf("TCK-%s-%d-%03d", ts, showID, r)
}
