// package scheduler

// import (
// 	"fmt"
// 	"log"
// 	"order-book-signal/internal"
// 	"order-book-signal/internal/models"
// 	"order-book-signal/internal/telegram"
// 	"strings"
// 	"time"

// 	"github.com/robfig/cron/v3"
// )

// // ScheduleMissedOrdersSummary schedules a daily job at 8 AM IST to send missed orders
// func ScheduleMissedOrdersSummary(bot *telegram.TelegramBot) {
// 	loc, _ := time.LoadLocation("Asia/Kolkata")
// 	c := cron.New(cron.WithLocation(loc))

// 	// Run every day at 08:00 IST
// 	_, err := c.AddFunc("CRON_TZ=Asia/Kolkata 0 8 * * *", func() {
// 		runMissedOrdersSummary(bot, loc)
// 	})
// 	if err != nil {
// 		log.Printf("Failed to schedule missed orders summary: %v", err)
// 		return
// 	}

// 	c.Start()
// 	log.Println("📅 Scheduled missed orders summary job to run daily at 8 AM IST")
// }

// // RunMissedOrdersSummaryOnce allows manual, immediate execution (useful for testing)
// func RunMissedOrdersSummaryOnce(bot *telegram.TelegramBot) {
// 	loc, _ := time.LoadLocation("Asia/Kolkata")
// 	runMissedOrdersSummary(bot, loc)
// }

// func runMissedOrdersSummary(bot *telegram.TelegramBot, loc *time.Location) {
// 	log.Println("🕗 Running missed orders summary job...")

// 	// Get missed orders for previous working day
// 	orders, err := internal.GetPreviousDayMissedOrders()
// 	if err != nil {
// 		log.Printf("❌ Error fetching missed orders: %v", err)
// 		return
// 	}

// 	if len(orders) == 0 {
// 		log.Println("ℹ️ No missed orders to report for previous working day")
// 		return
// 	}

// 	// Categorize by impact level
// 	var highImpact, mediumImpact, lowImpact, noRevenue []models.MissedOrder
// 	for _, order := range orders {
// 		if order.Revenue <= 0 {
// 			noRevenue = append(noRevenue, order)
// 			continue
// 		}
// 		ratio := order.OrderValue / order.Revenue
// 		switch {
// 		case ratio >= 0.5:
// 			highImpact = append(highImpact, order)
// 		case ratio >= 0.2:
// 			mediumImpact = append(mediumImpact, order)
// 		default:
// 			lowImpact = append(lowImpact, order)
// 		}
// 	}

// 	// Build message using Markdown
// 	var finalMsg strings.Builder
// 	finalMsg.WriteString("📊 *Missed Orders Summary*\n\n")

// 	// Determine the target date label for header (Friday for Sat/Sun/Mon; else yesterday)
// 	now := time.Now().In(loc)
// 	headerDate := now.AddDate(0, 0, -1)
// 	if now.Weekday() == time.Monday {
// 		headerDate = now.AddDate(0, 0, -3)
// 	} else if now.Weekday() == time.Sunday {
// 		headerDate = now.AddDate(0, 0, -2)
// 	} else if now.Weekday() == time.Saturday {
// 		headerDate = now.AddDate(0, 0, -1)
// 	}
// 	finalMsg.WriteString(fmt.Sprintf("*📅 Date:* %s\n\n", headerDate.Format("Monday, 02 Jan 2006")))

// 	if len(highImpact) > 0 {
// 		finalMsg.WriteString("*🚨 High Impact (>50% Revenue)*\n")
// 		finalMsg.WriteString(formatMissedOrdersMarkdown(highImpact))
// 		finalMsg.WriteString("\n")
// 	}
// 	if len(mediumImpact) > 0 {
// 		finalMsg.WriteString("*⚠️ Medium Impact (20-50% Revenue)*\n")
// 		finalMsg.WriteString(formatMissedOrdersMarkdown(mediumImpact))
// 		finalMsg.WriteString("\n")
// 	}
// 	if len(lowImpact) > 0 {
// 		finalMsg.WriteString("*🔍 Low Impact (<20% Revenue)*\n")
// 		finalMsg.WriteString(formatMissedOrdersMarkdown(lowImpact))
// 		finalMsg.WriteString("\n")
// 	}
// 	if len(noRevenue) > 0 {
// 		finalMsg.WriteString("*ℹ️ No Revenue Data*\n")
// 		finalMsg.WriteString(formatMissedOrdersMarkdown(noRevenue))
// 		finalMsg.WriteString("\n")
// 	}

// 	finalMsg.WriteString(fmt.Sprintf("\n_Generated at %s_", now.Format("02 Jan 2006 15:04:05 MST")))

// 	if err := bot.SendMessage(finalMsg.String(), "MARKDOWN"); err != nil {
// 		log.Printf("❌ Error sending Telegram message: %v", err)
// 		return
// 	}

// 	log.Printf("✅ Successfully sent %d missed orders to Telegram", len(orders))
// 	// NOTE: Do NOT delete from DB (history preserved)
// }

// func formatMissedOrdersMarkdown(orders []models.MissedOrder) string {
// 	if len(orders) == 0 {
// 		return "No orders in this category\n"
// 	}

//		var sb strings.Builder
//		for _, order := range orders {
//			sb.WriteString("────────────────────────────\n")
//			sb.WriteString(fmt.Sprintf("🏢 *%s*\n", order.Company))
//			if order.ISIN != "" {
//				sb.WriteString(fmt.Sprintf("🔖 ISIN: `%s`\n", order.ISIN))
//			}
//			sb.WriteString(fmt.Sprintf("💰 Order Value: ₹%.2f Cr\n", order.OrderValue))
//			if order.Revenue > 0 {
//				sb.WriteString(fmt.Sprintf("📈 Revenue: ₹%.2f Cr\n", order.Revenue))
//				impact := (order.OrderValue / order.Revenue) * 100
//				sb.WriteString(fmt.Sprintf("📊 Impact: %.2f%%\n", impact))
//			}
//			if order.Desc != "" {
//				sb.WriteString(fmt.Sprintf("📝 *Announcement:* %s\n", order.Desc))
//			}
//			if !order.AnDate.IsZero() {
//				sb.WriteString(fmt.Sprintf("📅 %s\n", order.AnDate.In(time.FixedZone("IST", 19800)).Format("02 Jan 2006")))
//			}
//		}
//		sb.WriteString("────────────────────────────\n")
//		return sb.String()
//	}
package scheduler

import (
	"fmt"
	"log"
	"order-book-signal/internal"
	"order-book-signal/internal/models"
	"order-book-signal/internal/telegram"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// ScheduleMissedOrdersSummary schedules a daily job at 8 AM IST to send missed orders
func ScheduleMissedOrdersSummary(bot *telegram.TelegramBot) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	c := cron.New(cron.WithLocation(loc))

	// Run every day at 08:00 IST
	_, err := c.AddFunc("CRON_TZ=Asia/Kolkata 0 8 * * *", func() {
		runMissedOrdersSummary(bot, loc)
	})
	if err != nil {
		log.Printf("Failed to schedule missed orders summary: %v", err)
		return
	}

	c.Start()
	log.Println("📅 Scheduled missed orders summary job to run daily at 8 AM IST")
}

// RunMissedOrdersSummaryOnce allows manual, immediate execution (useful for testing)
func RunMissedOrdersSummaryOnce(bot *telegram.TelegramBot) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	runMissedOrdersSummary(bot, loc)
}

func runMissedOrdersSummary(bot *telegram.TelegramBot, loc *time.Location) {
	log.Println("🕗 Running missed orders summary job...")

	// Get missed orders for previous working day
	orders, err := internal.GetPreviousDayMissedOrders()
	if err != nil {
		log.Printf("❌ Error fetching missed orders: %v", err)
		return
	}

	if len(orders) == 0 {
		log.Println("ℹ️ No missed orders to report for previous working day")
		return
	}

	// Categorize by impact level
	var highImpact, mediumImpact, lowImpact, noRevenue []models.MissedOrder
	for _, order := range orders {
		if order.Revenue <= 0 {
			noRevenue = append(noRevenue, order)
			continue
		}
		ratio := order.OrderValue / order.Revenue
		switch {
		case ratio >= 0.5:
			highImpact = append(highImpact, order)
		case ratio >= 0.2:
			mediumImpact = append(mediumImpact, order)
		default:
			lowImpact = append(lowImpact, order)
		}
	}

	// Build message using Markdown
	var finalMsg strings.Builder
	finalMsg.WriteString("📊 *Missed Orders Summary*\n\n")

	// Determine the target date label for header (Friday for Sat/Sun/Mon; else yesterday)
	now := time.Now().In(loc)
	headerDate := now.AddDate(0, 0, -1)
	if now.Weekday() == time.Monday {
		headerDate = now.AddDate(0, 0, -3)
	} else if now.Weekday() == time.Sunday {
		headerDate = now.AddDate(0, 0, -2)
	} else if now.Weekday() == time.Saturday {
		headerDate = now.AddDate(0, 0, -1)
	}
	finalMsg.WriteString(fmt.Sprintf("*📅 Date:* %s\n\n", headerDate.Format("Monday, 02 Jan 2006")))

	if len(highImpact) > 0 {
		finalMsg.WriteString("*🚨 High Impact (>50% Revenue)*\n")
		finalMsg.WriteString(formatMissedOrdersMarkdown(highImpact))
		finalMsg.WriteString("\n")
	}
	if len(mediumImpact) > 0 {
		finalMsg.WriteString("*⚠️ Medium Impact (20-50% Revenue)*\n")
		finalMsg.WriteString(formatMissedOrdersMarkdown(mediumImpact))
		finalMsg.WriteString("\n")
	}
	if len(lowImpact) > 0 {
		finalMsg.WriteString("*🔍 Low Impact (<20% Revenue)*\n")
		finalMsg.WriteString(formatMissedOrdersMarkdown(lowImpact))
		finalMsg.WriteString("\n")
	}
	if len(noRevenue) > 0 {
		finalMsg.WriteString("*ℹ️ No Revenue Data*\n")
		finalMsg.WriteString(formatMissedOrdersMarkdown(noRevenue))
		finalMsg.WriteString("\n")
	}

	finalMsg.WriteString(fmt.Sprintf("\n_Generated at %s_", now.Format("02 Jan 2006 15:04:05 MST")))

	if err := bot.SendMessage(finalMsg.String(), "MARKDOWN"); err != nil {
		log.Printf("❌ Error sending Telegram message: %v", err)
		return
	}

	log.Printf("✅ Successfully sent %d missed orders to Telegram", len(orders))
	// NOTE: Do NOT delete from DB (history preserved)
}

func formatMissedOrdersMarkdown(orders []models.MissedOrder) string {
	if len(orders) == 0 {
		return "No orders in this category\n"
	}

	var sb strings.Builder
	for _, order := range orders {
		sb.WriteString("────────────────────────────\n")
		sb.WriteString(fmt.Sprintf("🏢 *%s*\n", order.Company))
		if order.ISIN != "" {
			sb.WriteString(fmt.Sprintf("🔖 ISIN: `%s`\n", order.ISIN))
		}
		sb.WriteString(fmt.Sprintf("💰 Order Value: ₹%.2f Cr\n", order.OrderValue))
		if order.Revenue > 0 {
			sb.WriteString(fmt.Sprintf("📈 Revenue: ₹%.2f Cr\n", order.Revenue))
			impact := (order.OrderValue / order.Revenue) * 100
			sb.WriteString(fmt.Sprintf("📊 Impact: %.2f%%\n", impact))
		}
		if order.Desc != "" {
			sb.WriteString(fmt.Sprintf("📝 *Announcement:* %s\n", order.Desc))
		}
		if !order.AnDate.IsZero() {
			sb.WriteString(fmt.Sprintf("📅 %s\n", order.AnDate.In(time.FixedZone("IST", 19800)).Format("02 Jan 2006")))
		}
	}
	sb.WriteString("────────────────────────────\n")
	return sb.String()
}
