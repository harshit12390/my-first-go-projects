package main

import (
	"log"
	"order-book-signal/internal/scheduler"
	"order-book-signal/internal/telegram"
)

func main() {
	// Apna Telegram bot config
	bot := telegram.NewTelegramBot([]telegram.BotConfig{
		{
			BotToken: "8438369759:AAE4g2od5dIpUBfAbK7kAGQ-h9tK_e3pE20",
			ChatID:   "1728111561",
		},
	})

	// Roz subah 8 baje summary bhejne ka schedule
	scheduler.ScheduleMissedOrdersSummary(bot)

	log.Println("📅 Scheduler started... waiting for 8 AM trigger")
	select {} // infinite wait (program band na ho)
}
