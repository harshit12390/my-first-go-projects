// package internal

// import (
// 	"order-book-signal/internal/database"
// 	"order-book-signal/internal/models"
// 	"time"
// )

// // TimeNow is package-level to allow overriding in tests
// var TimeNow = time.Now

// // GetMissedOrdersForToday fetches missed orders based on the current day
// // Monday-Friday (Weekdays): Fetches only the previous day's orders
// // Saturday-Sunday (Weekend): Fetches orders from after Friday's market close
// func GetMissedOrdersForToday() ([]models.MissedOrder, error) {
// 	// Current time aur day nikaalo
// 	now := TimeNow() //system ka current time le
// 	weekday := now.Weekday()

// 	// Variables to store start and end time
// 	var startTime, endTime time.Time

// 	switch {

// 	case weekday == time.Monday:

// 		friday := now.AddDate(0, 0, -3)

// 		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 15, 30, 0, 0, now.Location())
// 		endTime = now

// 	// Agar Sunday hai

// 	case weekday == time.Sunday:
// 		// 2 din pichhe jao (Friday pe aajayega)
// 		friday := now.AddDate(0, 0, -2)
// 		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 15, 30, 0, 0, now.Location())
// 		endTime = now

// 	// Agar Saturday hai
// 	case weekday == time.Saturday:
// 		// 1 din pichhe jao (Friday pe aajayega)
// 		friday := now.AddDate(0, 0, -1)
// 		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 15, 30, 0, 0, now.Location())
// 		endTime = now

// 	default:

// 		yesterday := now.AddDate(0, 0, -1)
// 		// Pura din (00:00:00 se 23:59:59)
// 		startTime = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, now.Location())
// 		endTime = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 59, 59, 0, now.Location())
// 	}

// 	return database.GetMissedOrdersBetween(startTime, endTime)
// }

// // GetPreviousDayMissedOrders fetches missed orders for the previous working day
// // - Monday: Gets Friday's orders
// // - Sunday: Gets Friday's orders
// // - Saturday: Gets Friday's orders
// // - Tuesday–Friday: Gets previous day's orders
// func GetPreviousDayMissedOrders() ([]models.MissedOrder, error) {
// 	now := TimeNow()
// 	loc, _ := time.LoadLocation("Asia/Kolkata")
// 	now = now.In(loc)

// 	var startTime, endTime time.Time

// 	switch now.Weekday() {
// 	case time.Monday:
// 		// Monday: Get Friday's orders (3 days back)
// 		friday := now.AddDate(0, 0, -3)
// 		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 0, 0, 0, 0, loc)
// 		endTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 23, 59, 59, 0, loc)
// 	case time.Sunday:
// 		// Sunday: Get Friday's orders (2 days back)
// 		friday := now.AddDate(0, 0, -2)
// 		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 0, 0, 0, 0, loc)
// 		endTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 23, 59, 59, 0, loc)
// 	case time.Saturday:
// 		// Saturday: Get Friday's orders (1 day back)
// 		friday := now.AddDate(0, 0, -1)
// 		startTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 0, 0, 0, 0, loc)
// 		endTime = time.Date(friday.Year(), friday.Month(), friday.Day(), 23, 59, 59, 0, loc)
// 	default:
// 		// Tuesday–Friday: Get previous day's orders
// 		yesterday := now.AddDate(0, 0, -1)
// 		startTime = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, loc)
// 		endTime = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 23, 59, 59, 0, loc)
// 	}

//		return database.GetMissedOrdersBetween(startTime, endTime)
//	}
package internal

import (
	"order-book-signal/internal/database"
	"order-book-signal/internal/models"
	"time"
)

// TimeNow is package-level to allow overriding in tests
var TimeNow = time.Now

// GetPreviousDayMissedOrders fetches missed orders for the previous working day
// - Monday: Friday's orders
// - Sunday: Friday's orders
// - Saturday: Friday's orders
// - Tuesday–Friday: Previous day's orders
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
