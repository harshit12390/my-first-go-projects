package internal

import (
	"order-book-signal/internal/database"
	"order-book-signal/internal/models"
	"time"
)

// TimeNow allows overriding in tests
var TimeNow = time.Now

func GetPreviousDayMissedOrders() ([]models.MissedOrder, error) {
	now := TimeNow()
	loc, _ := time.LoadLocation("Asia/Kolkata")
	now = now.In(loc)

	var startTime, endTime time.Time
	switch now.Weekday() {
	case time.Monday:
		friday := now.AddDate(0, 0, -3)
		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 0, 0, 0, 0, loc)
		endTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 23, 59, 59, 0, loc)
	case time.Sunday:
		friday := now.AddDate(0, 0, -2)
		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 0, 0, 0, 0, loc)
		endTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 23, 59, 59, 0, loc)
	case time.Saturday:
		friday := now.AddDate(0, 0, -1)
		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 0, 0, 0, 0, loc)
		endTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 23, 59, 59, 0, loc)
	default:
		yesterday := now.AddDate(0, 0, -1)
		startTime = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, loc)
		endTime = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 59, 59, 0, loc)
	}

	return database.GetMissedOrdersBetween(startTime, endTime)
}
