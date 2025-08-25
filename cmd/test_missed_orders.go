package main

import (
	"fmt"
	"log"
	"order-book-signal/internal"
)

func main() {
	// Missed orders के लिए function call करें
	orders, err := internal.GetMissedOrdersForToday()
	if err != nil {
		log.Fatalf("Error getting missed orders: %v", err)
	}

	// परिणाम दिखाएं
	fmt.Println("=== Missed Orders ===")
	fmt.Printf("कुल %d ऑर्डर मिले\n", len(orders))
	
	// पहले 5 ऑर्डर दिखाएं (अगर हैं तो)
	maxOrders := 5
	for i, order := range orders {
		if i >= maxOrders {
			fmt.Printf("... और %d और ऑर्डर\n", len(orders)-maxOrders)
			break
		}
		fmt.Printf("%d. %+v\n", i+1, order)
	}
}
