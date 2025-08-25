package internal

import (
	"order-book-signal/internal/database" // Added database import
	"order-book-signal/internal/models"
	"time"
)

// GetMissedOrdersForToday fetches missed orders based on the current day
// Monday-Friday (Weekdays): Fetches only the previous day's orders
// Saturday-Sunday (Weekend): Fetches orders from after Friday's market close
func GetMissedOrdersForToday() ([]models.MissedOrder, error) {
	// Current time aur day nikaalo
	now := time.Now()
	weekday := now.Weekday()

	// Variables to store start and end time
	var startTime, endTime time.Time

	// Check karo konsa day hai
	switch {
	// Agar Monday hai
	case weekday == time.Monday:
		// 3 din pichhe jao (Friday pe aajayega)
		friday := now.AddDate(0, 0, -3)
		// Time set karo Friday ko 3:30 PM
		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 15, 30, 0, 0, now.Location())
		endTime = now

	// Agar Sunday hai
	case weekday == time.Sunday:
		// 2 din pichhe jao (Friday pe aajayega)
		friday := now.AddDate(0, 0, -2)
		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 15, 30, 0, 0, now.Location())
		endTime = now

	// Agar Saturday hai
	case weekday == time.Saturday:
		// 1 din pichhe jao (Friday pe aajayega)
		friday := now.AddDate(0, 0, -1)
		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 15, 30, 0, 0, now.Location())
		endTime = now

	// Agar Tuesday se Friday tak koi bhi day ho
	default:
		// Kal ka din nikaalo
		yesterday := now.AddDate(0, 0, -1)
		// Pura din (00:00:00 se 23:59:59)
		startTime = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, now.Location())
		endTime = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 59, 59, 0, now.Location())
	}

	// Database se data lao with database package prefix
	return database.GetMissedOrdersBetween(startTime, endTime)
}
