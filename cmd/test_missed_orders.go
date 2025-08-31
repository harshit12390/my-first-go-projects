// package main

// import (
// 	"fmt"
// 	"log"
// 	"order-book-signal/internal"
// 	"time"
// )

// func main() {
// 	TestMissedOrders()
// }

// func TestMissedOrders() {
// 	// Test different days
// 	testDays := []struct {
// 		name string
// 		date time.Time
// 	}{
// 		{"Monday", time.Date(2023, 9, 4, 10, 0, 0, 0, time.UTC)},    // Monday
// 		{"Sunday", time.Date(2023, 9, 3, 10, 0, 0, 0, time.UTC)},    // Sunday
// 		{"Saturday", time.Date(2023, 9, 2, 10, 0, 0, 0, time.UTC)},  // Saturday
// 		{"Friday", time.Date(2023, 9, 1, 10, 0, 0, 0, time.UTC)},    // Friday
// 		{"Thursday", time.Date(2023, 8, 31, 10, 0, 0, 0, time.UTC)}, // Thursday
// 	}

// 	for _, day := range testDays {
// 		fmt.Printf("\n=== Testing %s (%s) ===\n", day.name, day.date.Format("2006-01-02"))

// 		// Set the current time for testing
// 		internal.TimeNow = func() time.Time { return day.date }

// 		// Call the function
// 		orders, err := internal.GetPreviousDayMissedOrders()
// 		if err != nil {
// 			log.Printf("Error: %v", err)
// 			continue
// 		}

// 		// Print results
// 		fmt.Printf("Found %d orders\n", len(orders))
// 		for i, order := range orders {
// 			fmt.Printf("%d. %s - %s (₹%.2f Cr)\n",
// 				i+1,
// 				order.Company,
// 				order.Desc,
// 				order.OrderValue,
// 			)
// 		}
// 	}

// }

package main

import (
	"fmt"
	"order-book-signal/internal"
	"time"
)

func main() {
	loc, _ := time.LoadLocation("Asia/Kolkata")

	tests := []struct {
		label string
		t     time.Time
	}{
		{"Tuesday (expects Monday)", time.Date(2025, 1, 7, 10, 0, 0, 0, loc)},   // Tue
		{"Friday (expects Thursday)", time.Date(2025, 1, 10, 10, 0, 0, 0, loc)}, // Fri
		{"Saturday (expects Friday)", time.Date(2025, 1, 11, 10, 0, 0, 0, loc)}, // Sat
		{"Sunday (expects Friday)", time.Date(2025, 1, 12, 10, 0, 0, 0, loc)},   // Sun
		{"Monday (expects Friday)", time.Date(2025, 1, 13, 10, 0, 0, 0, loc)},   // Mon
	}

	for _, tc := range tests {
		internal.TimeNow = func() time.Time { return tc.t }
		orders, err := internal.GetPreviousDayMissedOrders()
		fmt.Println("=========================================")
		fmt.Println("Case:", tc.label, "Now:", tc.t.Format("Mon 02 Jan 2006 15:04"))
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Printf("Fetched %d missed orders\n", len(orders))
	}
}
