package scheduler

import (
	"fmt"
	"log"
	"order-book-signal/internal"
	"order-book-signal/internal/telegram"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

func ScheduleMissedOrdersSummary(bot *telegram.TelegramBot) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	c := cron.New(cron.WithLocation(loc))
	c.AddFunc("CRON_TZ=Asia/Kolkata 0 8 * * *", func() {
		runMissedOrdersSummary(bot, loc)
	})
	c.Start()
	log.Println("📅 Scheduled missed orders summary job to run daily at 8 AM IST")
}

func RunMissedOrdersSummaryOnce(bot *telegram.TelegramBot) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	runMissedOrdersSummary(bot, loc)
}

func runMissedOrdersSummary(bot *telegram.TelegramBot, loc *time.Location) {
	log.Println("🕗 Running missed orders summary job...")
	orders, err := internal.GetPreviousDayMissedOrders()
	if err != nil || len(orders) == 0 {
		log.Println("ℹ️ No missed orders to report")
		return
	}

	var finalMsg strings.Builder
	finalMsg.WriteString("📊 *Missed Orders Summary*\n\n")
	for _, order := range orders {
		finalMsg.WriteString(fmt.Sprintf("🏢 %s\n", order.Company))
		finalMsg.WriteString(fmt.Sprintf("💰 Order Value: ₹%.2f Cr\n", order.OrderValue))
		if order.Revenue > 0 {
			finalMsg.WriteString(fmt.Sprintf("📈 Revenue: ₹%.2f Cr\n", order.Revenue))
		}
		if order.Desc != "" {
			finalMsg.WriteString(fmt.Sprintf("📝 Announcement: %s\n", order.Desc))
		}
		finalMsg.WriteString("────────────────────────────\n")
	}
	bot.SendMessage(finalMsg.String(), "MARKDOWN")
	log.Printf("✅ Sent %d missed orders to Telegram", len(orders))
}
