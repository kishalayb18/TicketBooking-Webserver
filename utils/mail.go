package utils

import "log"

// SendEmail logs the email content. Replace with real SMTP later.
func SendEmail(to, subject, body string) error {
	log.Printf("\n--- EMAIL TO: %s ---\nSubject: %s\n%s\n--- END EMAIL ---\n", to, subject, body)
	return nil
}
