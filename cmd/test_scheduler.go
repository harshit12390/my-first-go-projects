package main

import (
	"log"
	"order-book-signal/internal/scheduler"
	"order-book-signal/internal/telegram"
)

func main() {
	bot := telegram.NewTelegramBot([]telegram.BotConfig{
		{
			BotToken: "8438369759:AAE4g2od5dIpUBfAbK7kAGQ-h9tK_e3pE20",
			ChatID:   "1728111561",
		},
	})

	log.Println("🚀 Testing missed orders summary once...")
	scheduler.RunMissedOrdersSummaryOnce(bot)
}
