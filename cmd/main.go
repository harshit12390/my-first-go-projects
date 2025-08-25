package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"

	"order-book-signal/internal/bseapi"
	"order-book-signal/internal/database"
	"order-book-signal/internal/models"
	"order-book-signal/internal/redis"
	"order-book-signal/internal/scheduler"
	"order-book-signal/internal/telegram"
	"order-book-signal/internal/web"
)

// sentSignals tracks which scripts have already been processed
var (
	signalMutex  sync.Mutex
	signalMap    = make(map[string]bool)
	tredisClient *redis.Client
)

// hasSignalBeenSent checks if a signal has already been sent for the given scripCode
// by checking the in-memory cache
func hasSignalBeenSent(scripCode string) bool {
	signalMutex.Lock()
	defer signalMutex.Unlock()
	return signalMap[scripCode]
}

// hasSignalBeenSentInRedis checks if a signal has been sent for the given scripCode in Redis
func hasSignalBeenSentInRedis(isin string) bool {
	if tredisClient == nil {
		return false
	}

	ctx := context.Background()
	exists, err := tredisClient.Exists(ctx, "order:"+isin)
	if err != nil {
		log.Printf("Error checking Redis for signal: %v", err)
		return false
	}
	return exists > 0
}

// hasSignalBeenSentAnywhere checks both in-memory and Redis for existing signals
func hasSignalBeenSentAnywhere(scripCode string, isin string) bool {
	if hasSignalBeenSent(scripCode) {
		return true
	}
	return hasSignalBeenSentInRedis(isin)
}

// markSignalAsSent marks a script as processed
func markSignalAsSent(scripCode string, isin string) {
	// Update in-memory cache
	signalMutex.Lock()
	signalMap[scripCode] = true
	signalMutex.Unlock()

	// Update Redis if available
	if tredisClient != nil {
		ctx := context.Background()
		err := tredisClient.MarkSignalAsSent(ctx, isin)
		if err != nil {
			log.Printf("Error marking signal as sent in Redis: %v", err)
		}
	}
}

func initRedis() (*redis.Client, error) {
	// Initialize Redis client
	// TODO: Move these to environment variables
	redisAddr := "localhost:6379"
	redisDB := 0

	client, err := redis.NewClient(redisAddr, redisDB)
	if err != nil {
		log.Printf("Warning: Failed to initialize Redis client: %v. Falling back to in-memory tracking.", err)
		return nil, err
	}

	return client, nil
}

func main() {
	log.Println("🚀 Starting Order Book Signal Application")

	// ─── Step 1: Initialize Asset Map ──────────────────────────────
	log.Println("🔍 Initializing asset map...")
	if err := bseapi.InitializeAssetMap(""); err != nil {
		log.Fatalf("❌ Failed to initialize asset map: %v", err)
	}
	log.Printf("✅ Asset map initialized with %d entries", len(bseapi.GetAssetMap()))

	// ─── Step 2: Connect to Main Database ──────────────────────────
	log.Println("🛢️ Connecting to main database...")
	config := database.NewConfig()
	if err := database.Connect(config); err != nil {
		log.Fatalf("❌ Failed to connect to main database: %v", err)
	}

	log.Println("📦 Running database migrations...")
	if err := database.Migrate(); err != nil {
		log.Fatalf("❌ Failed to run main database migrations: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("⚠️ Error closing main database: %v", err)
		} else {
			log.Println("✅ Database connection closed cleanly")
		}
	}()

	// ─── Step 3: Initialize Redis ──────────────────────────────────
	log.Println("🧠 Initializing Redis client...")
	var err error
	redisClient, err = initRedis()
	if err != nil {
		log.Printf("⚠️ Redis not available, falling back to in-memory signal tracking: %v", err)
	} else {
		log.Println("✅ Redis client initialized successfully")
	}

	// ─── Step 4: Initialize Telegram Bot ───────────────────────────
	log.Println("🤖 Initializing Telegram bot...")
	telegramBot := telegram.NewTelegramBot()
	if telegramBot != nil {
		log.Println("✅ Telegram bot initialized successfully")
	} else {
		log.Println("⚠️ Telegram bot not configured - set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID environment variables")
	}

	// ─── Step 5: Setup Scheduler and Jobs ──────────────────────────
	sched := scheduler.NewScheduler()
	log.Printf("📅 Market Hours: %s", sched.GetMarketHoursString())

	// Schedule BSE job
	go sched.RunWithSchedule(func() {
		log.Println("🏁 Starting BSE announcement analysis...")
		runBSEAnalysis(telegramBot)
	})

	// Schedule NSE job
	go sched.RunWithSchedule(func() {
		log.Println("🏁 Starting NSE announcement analysis...")
		runNSEAnalysis(telegramBot)
	})

	// Schedule Missed Orders Summary job at 8:30 AM
	scheduler.ScheduleMissedOrdersSummary(telegramBot)

	// ─── Step 6: Start HTTP Server ─────────────────────────────────
	log.Println("🌐 Starting web server on port 8080...")
	r := web.SetupRouter()
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("❌ Failed to start HTTP server: %v", err)
	}
}

func runBSEAnalysis(telegramBot *telegram.TelegramBot) {
	log.Println("🔍 Starting BSE order announcement analysis...")
	ist, _ := time.LoadLocation("Asia/Kolkata")

	startTime := time.Now()

	// ─── Step 1: Load IST Timezone ────────────────────────────────
	if _, err := time.LoadLocation("Asia/Kolkata"); err != nil {
		log.Printf("⚠️ Failed to load IST timezone: %v. Falling back to system time", err)
	}

	// ─── Step 2: Fetch Announcements from BSE ─────────────────────
	announcements, err := bseapi.FetchBSEOrderAnnouncements()
	if err != nil {
		log.Printf("❌ Error fetching BSE announcements: %v", err)
		if telegramBot != nil {
			telegramBot.SendError(fmt.Sprintf("Error fetching BSE announcements: %v", err))
		}
		return
	}

	// ─── Step 3: Handle No Announcements ──────────────────────────
	if len(announcements) == 0 {
		log.Println("ℹ️ No BSE announcements found, skipping processing")
		return
	}

	log.Printf("📦 Processing %d BSE announcements...", len(announcements))

	// ─── Step 4: Process Each Announcement ────────────────────────
	for _, a := range announcements {
		// Optional: uncomment to restrict to today's announcements
		if !isToday(a.DissemDT) {
			continue
		}

		filename := filepath.Base("https://www.bseindia.com/xml-data/corpfiling/AttachLive/" + a.ATTACHMENTNAME)

		// Skip already processed announcements
		if isAlreadyProcessed(filename) {
			log.Printf("🟡 Already processed: %s, skipping...", filename)
			continue
		}

		// Download and send to file parser
		log.Printf("🕒 [%s IST] (News Announcement Taken) for %s", startTime.In(ist).Format("2006-01-02T15:04:05.000"), filename)
		log.Printf("📥 (News Announcement Received) New order-related announcement for %s, downloading: %s", a.SLONGNAME, filename)
		if err := downloadAndSendToBseParser(a, filename, telegramBot); err != nil {
			log.Printf("❌ Failed to process %s: %v", filename, err)
		}
	}

	// ─── Step 5: Wrap Up ──────────────────────────────────────────
	endTime := time.Now()
	log.Printf("✅ BSE order announcement analysis complete. Duration: %s", endTime.Sub(startTime))
}

func downloadAndSendToBseParser(ann bseapi.BSEAnnouncement, filename string, telegramBot *telegram.TelegramBot) error {
	ist, _ := time.LoadLocation("Asia/Kolkata")

	// Convert announcement time to IST and log it
	announcementTime, err := ConvertAnDateToTime(ann.DissemDT)
	if err == nil {
		log.Printf("📢 Announcement time for %s: %s IST", filename, announcementTime.In(ist).Format("2006-01-02T15:04:05.000"))
	} else {
		log.Printf("⚠️ Failed to parse announcement time for %s", filename)
	}

	downloadStart := time.Now()
	log.Printf("🕒 [%s IST] Download started for %s", downloadStart.In(ist).Format("2006-01-02T15:04:05.000"), filename)

	// Define where to save the downloaded PDF
	localDir := "/home/ubuntu/data"
	//localDir := "/Users/appdeveloper/priceTrigger/data"
	localPath := filepath.Join(localDir, filename)

	// Step 1: Create directory if it doesn't exist
	if err := os.MkdirAll(localDir, os.ModePerm); err != nil {
		log.Printf("❌ Failed to create directory %s: %v", localDir, err)
		return err
	}

	// Step 2: Build request to download the PDF
	pdfURL := "https://www.bseindia.com/xml-data/corpfiling/AttachLive/" + ann.ATTACHMENTNAME
	req, err := http.NewRequest("GET", pdfURL, nil)
	if err != nil {
		log.Printf("❌ Failed to create HTTP request for %s: %v", pdfURL, err)
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://www.bseindia.com/")
	req.Header.Set("Origin", "https://www.bseindia.com")
	req.Header.Set("Accept", "application/pdf,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	// Step 3: Perform the HTTP request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("❌ HTTP request to BSE failed: %v", err)
		return err
	}
	defer resp.Body.Close()

	// Step 4: Check for successful response
	if resp.StatusCode != http.StatusOK {
		log.Printf("❌ PDF download failed with status code: %d", resp.StatusCode)
		return fmt.Errorf("PDF download failed with status code: %d", resp.StatusCode)
	}

	// Step 5: Save PDF to local file
	out, err := os.Create(localPath)
	if err != nil {
		log.Printf("❌ Failed to create local file %s: %v", localPath, err)
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		log.Printf("❌ Failed to write PDF to disk: %v", err)
		return err
	}

	downloadEnd := time.Now()
	log.Printf("✅ (News Announcement Donwloaded)[%s IST] Download completed for %s", downloadEnd.In(ist).Format("2006-01-02T15:04:05.000"), filename)

	log.Printf("🕒 [%s IST] Parser call started for %s", time.Now().In(ist).Format("2006-01-02T15:04:05.000"), filename)

	// Step 6: Send file to BSE file parser
	return callFileBseParser(filename, ann, telegramBot)
}

// callFileBseParser handles parsing of a downloaded BSE PDF file,
func callFileBseParser(filename string, ann bseapi.BSEAnnouncement, telegramBot *telegram.TelegramBot) error {
	ist, _ := time.LoadLocation("Asia/Kolkata")
	url := parserAPI + filename

	// Prepare request to file parser API
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		log.Printf("❌ Failed to create parser request: %v", err)
		return err
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("❌ Error calling parser API: %v", err)
		resp = nil // Explicitly mark as nil to detect parser failure
	}

	var orderValueDetected bool
	var val int
	if resp != nil {
		defer resp.Body.Close()
		log.Printf("✅ (News Announcement Parsed) [%s IST] Parser response received for %s", time.Now().In(ist).Format("2006-01-02T15:04:05.000"), filename)

		// Read parser response
		body, _ := io.ReadAll(resp.Body)
		log.Printf("📤 Parser Response for %s:\n%s", filename, string(body))

		var parsed map[string]string
		if err := json.Unmarshal(body, &parsed); err == nil {
			raw := parsed["order_value"]

			// Extract order value in crores using regex
			re := regexp.MustCompile(`"order_value_cr"\s*:\s*(\d+)`)
			match := re.FindStringSubmatch(raw)
			if len(match) == 2 {
				val, err = strconv.Atoi(match[1])
				if err == nil && val > 0 {
					log.Printf("🚨 Order Value Detected: %d Cr", val)
					orderValueDetected = true
				} else {
					log.Printf("⚠️ Invalid order value extracted: %v", err)
				}
			} else {
				log.Printf("⚠️ No order value detected in parser response for %s", filename)
			}
		} else {
			log.Printf("⚠️ Failed to parse JSON: %v", err)
		}
	} else {
		log.Printf("⚠️ Parser call failed, assuming parser failure for %s", filename)
	}

	// Fetch asset info using BSE code
	asset, exists := bseapi.GetAssetInfo(fmt.Sprintf("%d", ann.SCRIP_CD))
	if !exists {
		errMsg := fmt.Sprintf("Error fetching asset details for BSE code %s: %v", ann.SCRIP_CD, err)
		log.Println(errMsg)
		if telegramBot != nil {
			telegramBot.SendError(errMsg)
		}
		return nil
	}

	impactLevel := "Low"
	if asset.RevenueCr > 0 {
		impactPercent := (float64(val) / asset.RevenueCr) * 100
		switch {
		case impactPercent > 50:
			impactLevel = "High"
		case impactPercent >= 20:
			impactLevel = "Medium"
		default:
			impactLevel = "Low"
		}
	}

	log.Printf("ℹ️ Asset found: %s | Lot Size: %d", asset.CompanyName, asset.LotSize)
	log.Printf("ℹ️ Is Order Signal: %d", asset.IsOrderSignal)
	log.Printf("ℹ️ Order Value: %d Cr", val)
	log.Printf("ℹ️ Impact Level: %s", impactLevel)
	log.Printf("ℹ️ Market Cap: %v", asset.MarketCapCr)
	log.Printf("ℹ️ Revenue: %s", asset.RevenueCr)

	stock := models.Stock{
		BSECode:           asset.BSECode,
		NSECode:           asset.NSECode,
		ISIN:              asset.ISIN,
		Symbol:            asset.NSESymbol,
		IsSensex:          asset.BSEListed,
		IsNifty500:        asset.NSEListed,
		LotSize:           asset.LotSize,
		InstrumentQuality: asset.InstrumentQuality,
	}

	if asset.IsOrderSignal != 1 {
		log.Printf("❌ Order signal not enabled for %s, skipping order", asset.CompanyName)
		if telegramBot != nil {
			telegramBot.SendBSEAnnouncement(
				asset.CompanyName,
				ann.HEADLINE+"\n[Order signal not enabled]",
				filename,
				float64(val),
				ann.DissemDT,
				time.Now().Format("15:04:05"),
				asset.MarketCapCr,
				asset.RevenueCr,
				asset.PERatio,
				asset.FII,
				asset.DII,
				asset.PromoterHolding,
				asset.EPS,
				asset.ROE,
				asset.ROCE,
			)
		}
		announcementTime, _ := ConvertAnDateToTime(ann.DissemDT)
		signal := &models.OrderSignal{
			ScripCode:        strconv.Itoa(ann.SCRIP_CD),
			AnnouncementTime: announcementTime,
			SignalSentTime:   time.Now(),
			SignalSentStatus: "skipped",
			OrderValue:       float64(val),
			OrderType:        "buy",
			ResponseData:     "Order not placed: Order signal is false",
		}
		_ = database.CreateOrderSignal(signal)
		return nil
	}

	log.Printf("✅(News Announcement Processed) Order signal is true for %s, proceeding with order", asset.CompanyName)

	// Check Redis to prevent duplicate orders
	if redisClient != nil {
		ctx := context.Background()
		hasOrder, err := redisClient.HasOrderPlaced(ctx, asset.ISIN)
		if err != nil {
			log.Printf("⚠️ Redis check failed for ISIN %s: %v", asset.ISIN, err)
		} else if hasOrder {
			log.Printf("ℹ️ Order already placed for ISIN %s (double-check), skipping", asset.ISIN)
			return nil
		}
	}

	if err := telegramBot.SendBSEAnnouncement(
		asset.CompanyName,
		ann.HEADLINE,
		filename,
		float64(val),
		ann.DissemDT,
		time.Now().Format("15:04:05"),
		asset.MarketCapCr,
		asset.RevenueCr,
		asset.PERatio,
		asset.FII,
		asset.DII,
		asset.PromoterHolding,
		asset.EPS,
		asset.ROE,
		asset.ROCE,
	); err != nil {
		log.Printf("⚠️ Failed to send Telegram alert: %v", err)
	}

	if !isWeekday() {
		log.Printf("ℹ️ Weekend, order skipped for %s", ann.SLONGNAME)
		err := database.SaveMissedOrder(&models.MissedOrder{
			ISIN:        asset.ISIN,
			Company:     ann.SLONGNAME,
			FileName:    "https://www.bseindia.com/xml-data/corpfiling/AttachLive/" + filename,
			AnDate:      ann.DissemDT,
			Desc:        ann.HEADLINE,
			OrderValue:  float64(val),
			MarketCap:   asset.MarketCapCr,
			Revenue:     asset.RevenueCr,
			ImpactLevel: impactLevel,
			CreatedAt:   time.Now(),
		})
		if err != nil {
			return err
		}
		return nil
	}

	if !isMarketTimeIST() {
		log.Printf("ℹ️ Market closed, order skipped for %s", ann.SLONGNAME)
		err := database.SaveMissedOrder(&models.MissedOrder{
			ISIN:        asset.ISIN,
			Company:     ann.SLONGNAME,
			FileName:    "https://www.bseindia.com/xml-data/corpfiling/AttachLive/" + filename,
			AnDate:      ann.DissemDT,
			Desc:        ann.HEADLINE,
			OrderValue:  float64(val),
			MarketCap:   asset.MarketCapCr,
			Revenue:     asset.RevenueCr,
			ImpactLevel: impactLevel,
			CreatedAt:   time.Now(),
		})
		if err != nil {
			return err
		}
		return nil
	}

	// Handle degraded flow: if parser failed but isOrderSignal is 1, downgrade quantity using minimum investment
	if !orderValueDetected && asset.IsOrderSignal == 1 {
		log.Printf("⚠️ Parser failed but IsOrderSignal is 1 — proceeding with MINIMUM investment")
		stock.InstrumentQuality = 2 // downgrade to min investment of ₹50k
	}

	// Launch order placement in parallel
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		log.Printf("📈(News Announcement Punched)  [%s IST] Placing order for %s", time.Now().In(ist).Format("2006-01-02T15:04:05.000"), ann.SLONGNAME)
		err := placeOrder(ann, stock, "A")
		if err != nil {
			log.Printf("❌ Failed to place order for %s: %v", ann.SLONGNAME, err)
			announcementTime, _ := ConvertAnDateToTime(ann.DissemDT)
			signal := &models.OrderSignal{
				ScripCode:        strconv.Itoa(ann.SCRIP_CD),
				AnnouncementTime: announcementTime,
				SignalSentTime:   time.Now(),
				SignalSentStatus: "failed",
				ResponseData:     err.Error(),
			}
			_ = database.CreateOrderSignal(signal)
			telegramBot.SendError(fmt.Sprintf("Failed to place order for %s: %v", ann.SLONGNAME, err))
		}
	}()

	go func() {
		defer wg.Done()
		log.Printf("📈 (News Announcement Punched) [%s IST] Placing Super order for %s", time.Now().In(ist).Format("2006-01-02T15:04:05.000"), ann.SLONGNAME)
		var err error
		if stock.IsNifty500 {
			_, err = placeSuperOrderAPI(stock.NSECode, NSE_EQ, stock.LotSize, stock.InstrumentQuality)
		} else {
			_, err = placeSuperOrderAPI(stock.BSECode, BSE_EQ, stock.LotSize, stock.InstrumentQuality)
		}
		if err != nil {
			log.Printf("⚠️ Failed to place super order for %s: %v", ann.SLONGNAME, err)
		}
	}()

	wg.Wait()

	if redisClient != nil {
		ctx := context.Background()
		if err := redisClient.SetOrderPlaced(ctx, asset.ISIN); err != nil {
			log.Printf("⚠️ Redis write failed for ISIN %s: %v", asset.ISIN, err)
		} else {
			log.Printf("✅ Redis marked for ISIN %s (6h TTL)", asset.ISIN)
		}
	}

	if telegramBot != nil {
		_ = telegramBot.SendBSEAnnouncement(
			asset.CompanyName,
			fmt.Sprintf("✅ Order placed successfully for %s", asset.NSESymbol),
			filename,
			float64(val),
			ann.DissemDT,
			time.Now().Format("15:04:05"),
			asset.MarketCapCr,
			asset.RevenueCr,
			asset.PERatio,
			asset.FII,
			asset.DII,
			asset.PromoterHolding,
			asset.EPS,
			asset.ROE,
			asset.ROCE,
		)
	}
	return nil
}

// NSE BLOCK
const (
	userAgent = "Mozilla/5.0 (Linux; Android 8.0.0; SM‑G955U) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Mobile Safari/537.36"
	referer   = "https://www.nseindia.com/companies-listing/corporate-filings-announcements"
	parserAPI = "http://localhost:8001/parse-orderbook/"
	apiKey    = "your-api-key-here"
)

var subjectURLs = []string{
	"https://www.nseindia.com/api/corporate-announcements?index=equities&subject=Bagging%2FReceiving%20of%20orders%2Fcontracts",
	"https://www.nseindia.com/api/corporate-announcements?index=equities&subject=Awarding%20of%20order(s)%2Fcontract(s)",
	"https://www.nseindia.com/api/corporate-announcements?index=equities&subject=Awarding%20orders%2Fcontract",
	"https://www.nseindia.com/api/corporate-announcements?index=equities&subject=New%20Orders%2FContracts%2FBusiness",
	"https://www.nseindia.com/api/corporate-announcements?index=equities&subject=Receipt%20of%20Order",
}

type Announcement struct {
	Symbol  string `json:"symbol"`
	Desc    string `json:"attchmntText"`
	AnDate  string `json:"an_dt"`
	Attch   string `json:"attchmntFile"`
	Company string `json:"sm_name"`
	ISIN    string `json:"sm_isin"`
}

// ----- TIME HELPERS ----------------------------------------------------------

func isMarketTimeIST() bool {
	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		log.Printf("⚠️ Failed to load IST timezone: %v", err)
		location = time.FixedZone("IST", 5*3600+1800) // fallback
	}
	now := time.Now().In(location)
	hour, minutes := now.Hour(), now.Minute()
	return (hour > 9 || (hour == 9 && minutes >= 15)) && (hour < 15 || (hour == 15 && minutes <= 30))
}

func isWeekday() bool {
	location, _ := time.LoadLocation("Asia/Kolkata")
	weekday := time.Now().In(location).Weekday()
	return weekday >= time.Monday && weekday <= time.Friday
}

func isItToday(anDate string) bool {
	location, _ := time.LoadLocation("Asia/Kolkata")
	t, err := time.ParseInLocation("02-Jan-2006 15:04:05", anDate, location)
	if err != nil {
		return false
	}
	today := time.Now().In(location).Format("2006-01-02")
	return t.Format("2006-01-02") == today
}

func isToday(anDate string) bool {
	location, _ := time.LoadLocation("Asia/Kolkata")

	log.Printf("📨 Checking if announcement date is today: %s", anDate)

	// Extract the date part from "2025-07-30T12:09:47.21" → "2025-07-30"
	parts := strings.Split(anDate, "T")
	if len(parts) < 1 {
		log.Printf("❌ Invalid date format: %s", anDate)
		return false
	}
	announcementDate := parts[0]

	// Get today's date in same format
	today := time.Now().In(location).Format("2006-01-02")

	log.Printf("📅 Announcement Date: %s | 📆 Today: %s", announcementDate, today)

	return announcementDate == today
}

func getNSECookie() (string, error) {
	url := launcher.New().
		Headless(true). // or false, if you want to see the browser
		NoSandbox(true). // <== this is the key
		MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage("https://www.nseindia.com")
	page.MustWaitLoad()
	page.MustElement("body")
	time.Sleep(3 * time.Second)

	cookies := page.MustCookies()
	var cookieStr strings.Builder
	log.Printf("🔍 Captured %d cookies", len(cookies))
	for _, c := range cookies {
		cookieStr.WriteString(c.Name + "=" + c.Value + "; ")
	}
	return strings.TrimSpace(cookieStr.String()), nil
}

var (
	nseCookie   string
	lastFetched time.Time
	cookieMu    sync.Mutex
)

var (
	processedFiles = make(map[string]bool)
	processedMu    sync.Mutex
)

// Redis client for tracking placed orders
var (
	redisClient *redis.Client
)

// ConvertAnDateToTime parses NSE/BSE-style announcement date to time.Time in IST
func ConvertAnDateToTime(anDate string) (time.Time, error) {
	layouts := []string{
		"02-Jan-2006 15:04:05",
		"2006-01-02T15:04:05.000",
		"2006-01-02T15:04:05.00", // ← Add this
		"2006-01-02T15:04:05",    // ← For no fractional part
	}

	ist, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		log.Printf("⚠️ Failed to load IST timezone, defaulting to Local: %v", err)
		ist = time.Local
	}

	for _, layout := range layouts {
		parsedTime, err := time.ParseInLocation(layout, anDate, ist)
		if err == nil {
			return parsedTime, nil
		}
	}

	log.Printf("❌ Failed to parse date %s using known layouts", anDate)
	return time.Time{}, fmt.Errorf("unable to parse date: %s", anDate)
}

func isAlreadyProcessed(filename string) bool {
	processedMu.Lock()
	defer processedMu.Unlock()

	// Check an in-memory map first
	if processedFiles[filename] {
		return true
	}

	localPath := "/home/ubuntu/data/" + filename
	if _, err := os.Stat(localPath); err == nil {
		log.Printf("📁 Skipping %s: file already exists", filename)
		processedFiles[filename] = true // Avoid repeated checks
		return true
	}

	processedFiles[filename] = true
	return false
}

func fetchAnnouncements(client *http.Client, url string) ([]Announcement, error) {
	cookieMu.Lock()
	if time.Since(lastFetched) > 15*time.Minute || nseCookie == "" {
		log.Println("🔄 Refreshing NSE cookie...")
		c, err := getNSECookie()
		if err != nil {
			log.Printf("❌ Failed to fetch cookie: %v", err)
			cookieMu.Unlock()
			return nil, err
		}
		nseCookie = c
		lastFetched = time.Now()
		log.Printf("🍪 NSE Cookie: %s", nseCookie)
	}
	cookieMu.Unlock()

	log.Printf("🔍 Hitting NSE API URL: %s", url)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Referer", referer)
	req.Header.Set("User-Agent", userAgent)

	cookieMu.Lock()
	req.Header.Set("Cookie", nseCookie)
	cookieMu.Unlock()

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("❌ Error making request to NSE API: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	log.Printf("📡 NSE API Response - Status: %d %s, URL: %s", resp.StatusCode, resp.Status, url)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("⚠️ Non-200 status: %d", resp.StatusCode)
		return nil, nil
	}

	var anns []Announcement
	if err := json.Unmarshal(body, &anns); err != nil {
		log.Printf("⚠️ JSON parse error: %v", err)
		return nil, err
	}
	return anns, nil
}

func downloadAndSendToParser(ann Announcement, filename string, telegramBot *telegram.TelegramBot) error {
	log.Printf("🕐 %s - Starting downloadAndSendToParser for %s", time.Now().Format(time.RFC3339), filename)

	if err := os.MkdirAll("/home/ubuntu/data", os.ModePerm); err != nil {
		return err
	}

	req, err := http.NewRequest("GET", ann.Attch, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", referer)
	req.Header.Set("Cookie", nseCookie)
	req.Header.Set("Accept", "application/pdf,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Connection", "keep-alive")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("PDF download failed with status code: %d", resp.StatusCode)
	}

	localPath := "/home/ubuntu/data/" + filename
	out, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return err
	}

	log.Printf("🕐 %s - (News Announcement Downloaded by NSE) File downloaded: %s", time.Now().Format(time.RFC3339), localPath)
	return callFileParser(filename, ann, telegramBot)

}

func callFileParser(filename string, ann Announcement, telegramBot *telegram.TelegramBot) error {
	// Check if order already placed (using Redis)
	if redisClient != nil {
		ctx := context.Background()
		hasOrder, err := redisClient.HasOrderPlaced(ctx, ann.ISIN)
		if err != nil {
			log.Printf("⚠️ Error checking Redis for order status: %v", err)
		} else if hasOrder {
			log.Printf("ℹ️ Order already placed for ISIN %s, skipping", ann.ISIN)
			return nil
		}
	}

	ist, _ := time.LoadLocation("Asia/Kolkata")
	url := parserAPI + filename

	// Make request to parser API
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		log.Printf("❌ Failed to create parser request: %v", err)
		return err
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("❌ Error calling parser API: %v", err)
		resp = nil // treat as parser failure
	}

	var orderValueDetected bool
	var val int

	if resp != nil {
		defer resp.Body.Close()
		log.Printf("✅ (News Announcement Parsed by NSE) [%s IST] Parser response received for %s", time.Now().In(ist).Format("2006-01-02T15:04:05.000"), filename)

		body, _ := io.ReadAll(resp.Body)
		log.Printf("📤 Parser Response for %s:\n%s", filename, string(body))

		var parsed map[string]string
		if err := json.Unmarshal(body, &parsed); err == nil {
			raw := parsed["order_value"]
			re := regexp.MustCompile(`"order_value_cr"\s*:\s*(\d+)`)
			match := re.FindStringSubmatch(raw)
			if len(match) == 2 {
				val, err = strconv.Atoi(match[1])
				if err == nil && val > 0 {
					log.Printf("🚨 Order Value Detected: %d Cr", val)
					orderValueDetected = true
				}
			}
		}
	} else {
		log.Printf("⚠️ Parser call failed, assuming parser failure for %s", filename)
	}

	// Step: Asset lookup using ISIN or Symbol
	asset, exists := bseapi.GetAssetInfoByISIN(ann.ISIN)
	if !exists {
		log.Printf("ISIN %s not found, trying with Symbol %s...", ann.ISIN, ann.Symbol)
		asset, exists = bseapi.GetAssetInfoBySymbol(ann.Symbol)
	}
	if !exists {
		msg := fmt.Sprintf("Error fetching asset details for ISIN %s or Symbol %s", ann.ISIN, ann.Symbol)
		log.Println(msg)
		if telegramBot != nil {
			telegramBot.SendError(msg)
		}
		return nil
	}

	impactLevel := "Low"
	if asset.RevenueCr > 0 {
		impactPercent := (float64(val) / asset.RevenueCr) * 100
		switch {
		case impactPercent > 50:
			impactLevel = "High"
		case impactPercent >= 20:
			impactLevel = "Medium"
		default:
			impactLevel = "Low"
		}
	}

	log.Printf("ℹ️ Asset found: %s | Lot Size: %d", asset.CompanyName, asset.LotSize)
	log.Printf("ℹ️ Is Order Signal: %d", asset.IsOrderSignal)
	log.Printf("ℹ️ Order Value: %d Cr", val)
	log.Printf("ℹ️ Impact Level: %s", impactLevel)
	log.Printf("ℹ️ Market Cap: %v", asset.MarketCapCr)
	log.Printf("ℹ️ Revenue: %s", asset.RevenueCr)

	stock := models.Stock{
		BSECode:           asset.BSECode,
		NSECode:           asset.NSECode,
		ISIN:              asset.ISIN,
		Symbol:            asset.NSESymbol,
		IsSensex:          asset.BSEListed,
		IsNifty500:        asset.NSEListed,
		LotSize:           asset.LotSize,
		InstrumentQuality: asset.InstrumentQuality,
	}

	if asset.IsOrderSignal != 1 {
		log.Printf("❌ Order signal not enabled for %s, skipping order", asset.CompanyName)

		if telegramBot != nil {
			telegramBot.SendNSEAnnouncement(
				asset.CompanyName,
				ann.Desc+"\n[Order signal not enabled]",
				filename,
				float64(val),
				ann.AnDate,
				time.Now().Format("15:04:05"),
				asset.MarketCapCr,
				asset.RevenueCr,
				asset.PERatio,
				asset.FII,
				asset.DII,
				asset.PromoterHolding,
				asset.EPS,
				asset.ROE,
				asset.ROCE,
			)
		}

		announcementTime, _ := ConvertAnDateToTime(ann.AnDate)
		signal := &models.OrderSignal{
			ScripCode:        asset.BSECode,
			AnnouncementTime: announcementTime,
			SignalSentTime:   time.Now(),
			SignalSentStatus: "skipped",
			OrderValue:       float64(val),
			OrderType:        "buy",
			ResponseData:     "Order not placed: Order signal is false",
		}
		_ = database.CreateOrderSignal(signal)
		return nil
	}

	log.Printf("✅ (News Announcement Processed by NSE) Order signal is true for %s, proceeding with order", asset.CompanyName)

	// Final check before order placement
	if redisClient != nil {
		ctx := context.Background()
		hasOrder, err := redisClient.HasOrderPlaced(ctx, asset.ISIN)
		if err == nil && hasOrder {
			log.Printf("ℹ️ Order already placed for ISIN %s (double-check), skipping", asset.ISIN)
			return nil
		}
	}

	if telegramBot != nil {
		_ = telegramBot.SendNSEAnnouncement(
			asset.CompanyName,
			ann.Desc,
			filename,
			float64(val),
			ann.AnDate,
			time.Now().Format("15:04:05"),
			asset.MarketCapCr,
			asset.RevenueCr,
			asset.PERatio,
			asset.FII,
			asset.DII,
			asset.PromoterHolding,
			asset.EPS,
			asset.ROE,
			asset.ROCE,
		)
	}

	if !isWeekday() {
		log.Printf("ℹ️ Weekend, order skipped for %s", ann.Company)
		err := database.SaveMissedOrder(&models.MissedOrder{
			ISIN:        asset.ISIN,
			Company:     ann.Company,
			FileName:    filename,
			AnDate:      ann.AnDate,
			Desc:        ann.Desc,
			OrderValue:  float64(val),
			MarketCap:   asset.MarketCapCr,
			Revenue:     asset.RevenueCr,
			ImpactLevel: impactLevel,
			CreatedAt:   time.Now(),
		})
		if err != nil {
			return err
		}
		return nil
	}

	if !isMarketTimeIST() {
		log.Printf("ℹ️ Market closed, order skipped for %s", ann.Company)
		err := database.SaveMissedOrder(&models.MissedOrder{
			ISIN:        asset.ISIN,
			Company:     ann.Company,
			FileName:    filename,
			AnDate:      ann.AnDate,
			Desc:        ann.Desc,
			OrderValue:  float64(val),
			MarketCap:   asset.MarketCapCr,
			Revenue:     asset.RevenueCr,
			ImpactLevel: impactLevel,
			CreatedAt:   time.Now(),
		})
		if err != nil {
			return err
		}
		return nil
	}

	// 🟡 Degraded flow: No parser result but order signal is true — use min qty
	if !orderValueDetected && asset.IsOrderSignal == 1 {
		log.Printf("⚠️ Parser failed but IsOrderSignal is 1 — proceeding with MINIMUM investment")
		stock.InstrumentQuality = 2
	}

	// ✅ Place both NSE and Super Order concurrently
	var wg sync.WaitGroup
	wg.Add(2)

	var placeOrderErr error
	go func() {
		defer wg.Done()
		log.Printf("📈(News Announcement Punched by NSE) [%s IST] Placing NSE order for %s", time.Now().In(ist).Format("2006-01-02T15:04:05.000"), ann.Company)
		placeOrderErr = placeNseOrder(ann, stock, "A")
		if placeOrderErr != nil {
			announcementTime, _ := ConvertAnDateToTime(ann.AnDate)
			signal := &models.OrderSignal{
				ScripCode:        asset.BSECode,
				AnnouncementTime: announcementTime,
				SignalSentTime:   time.Now(),
				SignalSentStatus: "failed",
				ResponseData:     placeOrderErr.Error(),
			}
			_ = database.CreateOrderSignal(signal)
			if telegramBot != nil {
				telegramBot.SendError(fmt.Sprintf("Failed to place order for %s: %v", ann.Company, placeOrderErr))
			}
			log.Printf("❌ Failed to place order for %s: %v", ann.Company, placeOrderErr)
		}
	}()

	go func() {
		defer wg.Done()
		log.Printf("⚙️(News Announcement Punched by NSE) [%s IST] Placing super order for %s", time.Now().In(ist).Format("2006-01-02T15:04:05.000"), ann.Company)
		var resp *SuperOrderResponse
		var err error
		if stock.IsNifty500 {
			resp, err = placeSuperOrderAPI(stock.NSECode, NSE_EQ, stock.LotSize, stock.InstrumentQuality)
		} else {
			resp, err = placeSuperOrderAPI(stock.BSECode, BSE_EQ, stock.LotSize, stock.InstrumentQuality)
		}
		if err != nil {
			log.Printf("⚠️ Error placing super order for %s: %v", ann.Company, err)
		}
		_ = resp // response is ignored for now
	}()

	wg.Wait()

	// ✅ Set Redis key after successful order
	if redisClient != nil {
		ctx := context.Background()
		if err := redisClient.SetOrderPlaced(ctx, asset.ISIN); err != nil {
			log.Printf("⚠️ Failed to set Redis key for ISIN %s: %v", ann.ISIN, err)
		} else {
			log.Printf("✅ Redis key set for ISIN %s (6h TTL)", ann.ISIN)
		}
	}

	if telegramBot != nil {
		_ = telegramBot.SendNSEAnnouncement(
			asset.CompanyName,
			fmt.Sprintf("✅ Order placed successfully for %s", asset.NSESymbol),
			filename,
			float64(val),
			ann.AnDate,
			time.Now().Format("15:04:05"),
			asset.MarketCapCr,
			asset.RevenueCr,
			asset.PERatio,
			asset.FII,
			asset.DII,
			asset.PromoterHolding,
			asset.EPS,
			asset.ROE,
			asset.ROCE,
		)
	}

	return nil
}

func runNSEAnalysis(telegramBot *telegram.TelegramBot) {
	client := &http.Client{Timeout: 15 * time.Second}

	for {
		interval := 5 * time.Second
		if isMarketTimeIST() && isWeekday() {
			interval = 1 * time.Second
		} else {
			interval = 5 * time.Minute
		}
		log.Printf("⏰ Polling every %v", interval)

		var allAnnouncements []Announcement
		var wg sync.WaitGroup
		var mu sync.Mutex

		for _, subjectURL := range subjectURLs {
			wg.Add(1)
			go func(u string) {
				defer wg.Done()
				anns, err := fetchAnnouncements(client, u)
				if err != nil {
					log.Printf("❌ Error fetching from subject: %v", err)
					return
				}
				mu.Lock()
				allAnnouncements = append(allAnnouncements, anns...)
				mu.Unlock()
			}(subjectURL)
		}
		wg.Wait()

		for _, a := range allAnnouncements {
			if !isItToday(a.AnDate) {
				continue
			}
			filename := filepath.Base(a.Attch)

			if isAlreadyProcessed(filename) {
				log.Printf("🟡 Already processed %s, skipping...", filename)
				continue
			}

			log.Printf("📥 (News Announcement Received by NSE) Detected order-related announcement for %s, downloading %s", a.Symbol, filename)
			if err := downloadAndSendToParser(a, filename, telegramBot); err != nil {
				log.Printf("❌ Failed to process %s: %v", filename, err)
			}
		}

		time.Sleep(interval)
	}
}

// OrderType represents the type of order (MARKET/LIMIT/SL-MARKET/SL-LIMIT)
type OrderType string

const (
	MARKET    OrderType = "MARKET"
	LIMIT     OrderType = "LIMIT"
	SL_MARKET OrderType = "SL-MARKET"
	SL_LIMIT  OrderType = "SL-LIMIT"
)

// ProductType represents the product type (CNC/MIS/NRML/CO/BO)
type ProductType string

const (
	CNC  ProductType = "CNC"
	MIS  ProductType = "MIS"
	NRML ProductType = "NRML"
	CO   ProductType = "CO"
	BO   ProductType = "BO"
)

// ExchangeSegment represents the exchange segment (NSE/BSE/NFO/CDS/MCX)
type ExchangeSegment string

const (
	NSE_EQ ExchangeSegment = "NSE_EQ"
	BSE_EQ ExchangeSegment = "BSE_EQ"
	NFO    ExchangeSegment = "NFO"
	CDS    ExchangeSegment = "CDS"
	MCX    ExchangeSegment = "MCX"
)

// TradeRequest represents the payload for the trade API
type TradeRequest struct {
	Symbol          string          `json:"symbol"`
	SecurityID      string          `json:"securityId"`
	Category        string          `json:"category"`
	TransactionType string          `json:"transactionType,omitempty"`
	UseMockPrice    bool            `json:"useMockPrice,omitempty"`
	ExchangeSegment ExchangeSegment `json:"exchangeSegment"`
}

// TradeResponse represents the response from the trade API
type TradeResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	// Add more fields as per actual API response
}

type SuperOrderRequest struct {
	SecurityID      string          `json:"securityId"`
	Quantity        int             `json:"quantity"`
	Price           float64         `json:"price"`
	TargetPrice     float64         `json:"targetPrice"`
	StopLossPrice   float64         `json:"stopLossPrice"`
	TrailingJump    float64         `json:"trailingJump"`
	TransactionType string          `json:"transactionType"`
	OrderType       OrderType       `json:"orderType"`
	ProductType     ProductType     `json:"productType"`
	ExchangeSegment ExchangeSegment `json:"exchangeSegment"`
}

type SuperOrderResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	// Add more fields as per actual API response
}

// CallTradeAPI sends a trade request to the API and returns the response
func CallTradeAPI(req TradeRequest) (*TradeResponse, error) {
	url := "http://localhost:3000/api/trade/v3"
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}

	// Prepare the request
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("request error: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Log the cURL command for debugging
	curlCmd := fmt.Sprintf("curl -X POST \"%s\" \\\n"+
		"  -H \"Content-Type: application/json\" \\\n"+
		"  -d '%s'",
		url, body)
	log.Printf("\n=== cURL Request ===\n%s\n===================\n", curlCmd)

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http error: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read error: %w", err)
	}

	var tradeResp TradeResponse
	if err := json.Unmarshal(respBytes, &tradeResp); err != nil {
		return nil, fmt.Errorf("unmarshal error: %w", err)
	}

	return &tradeResp, nil
}

// LTPRequest represents the request payload for fetching last traded price
type LTPRequest struct {
	NSE []int `json:"NSE,omitempty"`
	BSE []int `json:"BSE,omitempty"`
}

// LTPResponse represents the response from the LTP API
type LTPResponse struct {
	NSE map[string]float64 `json:"NSE,omitempty"`
	BSE map[string]float64 `json:"BSE,omitempty"`
}

// fetchLTP fetches the last traded price for the given security IDs
func fetchLTP(nseIDs, bseIDs []int) (*LTPResponse, error) {
	reqBody := LTPRequest{
		NSE: nseIDs,
		BSE: bseIDs,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %v", err)
	}

	// TODO: Move base URL to config
	resp, err := http.Post("http://localhost:8090/api/v1/marketfeed/ltp", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error making request to LTP API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("received non-200 status code: %d, body: %s", resp.StatusCode, string(body))
	}

	var ltpResp LTPResponse
	if err := json.NewDecoder(resp.Body).Decode(&ltpResp); err != nil {
		return nil, fmt.Errorf("error decoding response: %v", err)
	}

	return &ltpResp, nil
}

// Exchange GetSecurityPrice fetches the last traded price for a specific security ID
type Exchange string

const (
	ExchangeNSE Exchange = "NSE"
	ExchangeBSE Exchange = "BSE"
)

// GetSecurityPrice fetches the last traded price for a specific security ID
func GetSecurityPrice(exchange Exchange, securityID int) (float64, error) {
	var nseIDs, bseIDs []int

	switch exchange {
	case ExchangeNSE:
		nseIDs = append(nseIDs, securityID)
	case ExchangeBSE:
		bseIDs = append(bseIDs, securityID)
	default:
		return 0, fmt.Errorf("unsupported exchange: %s", exchange)
	}

	ltpResp, err := fetchLTP(nseIDs, bseIDs)
	if err != nil {
		return 0, fmt.Errorf("error fetching LTP: %v", err)
	}

	securityIDStr := strconv.Itoa(securityID)

	var ltp float64
	switch exchange {
	case ExchangeNSE:
		if price, ok := ltpResp.NSE[securityIDStr]; ok {
			ltp = price
		} else {
			return 0, fmt.Errorf("price not found for security ID %d in %s", securityID, exchange)
		}
	case ExchangeBSE:
		if price, ok := ltpResp.BSE[securityIDStr]; ok {
			ltp = price
		} else {
			return 0, fmt.Errorf("price not found for security ID %d in %s", securityID, exchange)
		}
	}

	// Apply 0.05% increment to eat the order book
	adjustedPrice := ltp * 1.01

	log.Printf("LTP: %.2f, Adjusted Price: %.2f", ltp, adjustedPrice)

	return adjustedPrice, nil
}

// getInvestmentAmount returns the investment amount based on the stock price
func getInvestmentAmount(price float64, instrumentQuality int) float64 {
	switch instrumentQuality {
	case 1:
		return 300000 // 5L for highest quality instruments
	case 2:
		return 50000 // 50k for medium quality instruments
	case 3:
		return 100000 // 3L for lower quality instruments
	default:
		// Fallback to the original price-based logic if instrumentQuality is not 1, 2, or 3
		if price < 40 {
			return 50000
		}
		return 100000
	}
}

// calculateQuantity calculates the quantity based on current price and lot size
// It ensures the position size is appropriate for the stock's price and respects lot size
func calculateQuantity(ltp float64, lotSize int, instrumentQuality int) int {
	log.Printf("Calculating quantity for LTP: %.2f, Lot Size: %d", ltp, lotSize)
	if lotSize <= 0 {
		lotSize = 1 // Default to 1 if lotSize is invalid
	}

	// Get investment amount based on price
	investmentAmount := getInvestmentAmount(ltp, instrumentQuality)

	// Add 0.05% to the LTP to account for potential price movement
	adjustedPrice := ltp * 1.0005

	// Calculate base quantity by dividing investment amount by the adjusted price
	baseQuantity := investmentAmount / adjustedPrice

	// Round down to nearest multiple of lotSize
	quantity := int(baseQuantity/float64(lotSize)) * lotSize

	// Ensure minimum quantity is 1 lot
	if quantity < lotSize {
		quantity = lotSize
	}

	return quantity
}

// placeSuperOrderAPI calls the super order API with the given parameters
func placeSuperOrderAPI(securityID string, exchangeSegment ExchangeSegment, lotSize int, instrumentQuality int) (*SuperOrderResponse, error) {
	// Convert securityID to int for the API
	securityIDInt, err := strconv.Atoi(securityID)
	if err != nil {
		return nil, fmt.Errorf("invalid security ID: %v", err)
	}

	// Determine the exchange type
	var exchange Exchange
	switch exchangeSegment {
	case NSE_EQ:
		exchange = ExchangeNSE
	case BSE_EQ:
		exchange = ExchangeBSE
	default:
		return nil, fmt.Errorf("unsupported exchange segment: %s", exchangeSegment)
	}

	// Fetch the current price
	price, err := GetSecurityPrice(exchange, securityIDInt)
	if err != nil {
		return nil, fmt.Errorf("failed to get current price: %v", err)
	}
	// Round price to nearest 0.1 (one decimal place)
	price = math.Round(price*10) / 10

	// Use the fetched price if none was provided
	// if price == 0 {
	// 	price = currentPrice
	// }

	// Calculate target and stop loss prices (2% above and below the current price)
	targetPrice := math.Round(price*1.02*10) / 10
	stopLossPrice := math.Round(price*0.98*10) / 10
	trailingJump := math.Round(price*0.01*10) / 10 // 1% of the current price, rounded to 1 decimal place

	// Calculate quantity based on the given formula
	quantity := calculateQuantity(price, lotSize, instrumentQuality)

	log.Printf("Placing order - Security: %s, Price: %.2f, Qty: %d, Target: %.2f, SL: %.2f",
		securityID, price, quantity, targetPrice, stopLossPrice)

	// Prepare the request payload
	superReq := SuperOrderRequest{
		SecurityID:      securityID,
		Quantity:        quantity, // Calculated based on LTP and 5 lakhs
		Price:           price,
		TargetPrice:     targetPrice,
		StopLossPrice:   stopLossPrice,
		TrailingJump:    trailingJump,
		TransactionType: "BUY",
		OrderType:       LIMIT,
		ProductType:     CNC,
		ExchangeSegment: exchangeSegment,
	}

	// Convert the request to JSON
	reqBody, err := json.Marshal(superReq)
	if err != nil {
		return nil, fmt.Errorf("error marshaling super order request: %w", err)
	}

	// Log the curl command for debugging
	curlCmd := fmt.Sprintf(`curl -X POST "http://localhost:8090/api/v1/super-order" \
  -H "Content-Type: application/json" \
  -d '%s'`, reqBody)
	log.Printf("\n=== Super Order API Request ===\n%s\n==============================\n", curlCmd)

	// Create a new HTTP request
	req, err := http.NewRequest("POST", "http://localhost:8090/api/v1/super-order", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("error creating HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Make the HTTP request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making HTTP request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading super order response: %w", err)
	}

	var superResp SuperOrderResponse
	if err := json.Unmarshal(respBytes, &superResp); err != nil {
		return nil, fmt.Errorf("error unmarshaling super order response: %w", err)
	}

	return &superResp, nil
}

// placeOrder calls the trade API in the specified mode (A, B, or C)
func placeOrder(ann bseapi.BSEAnnouncement, stock models.Stock, mode string) error {
	var exchangeSegment ExchangeSegment = BSE_EQ
	symbol := stock.BSECode
	securityID := stock.BSECode

	if stock.IsNifty500 {
		exchangeSegment = NSE_EQ
		symbol = stock.Symbol
		securityID = stock.NSECode
	}

	// For modes A and B, use the regular trade API
	req := TradeRequest{
		Symbol:          symbol,
		SecurityID:      securityID,
		Category:        "A",
		ExchangeSegment: exchangeSegment,
	}

	if mode == "B" {
		req.TransactionType = "SELL"
	}

	resp, err := CallTradeAPI(req)
	if err != nil {
		return fmt.Errorf("trade API error: %w", err)
	}
	fmt.Printf("Trade API response: %+v\n", resp)
	return nil
}

// placeOrder calls the trade API in the specified mode (A, B, or C)
func placeNseOrder(ann Announcement, stock models.Stock, mode string) error {
	var exchangeSegment ExchangeSegment = BSE_EQ
	symbol := stock.BSECode
	securityID := stock.BSECode

	if stock.IsNifty500 {
		exchangeSegment = NSE_EQ
		symbol = stock.Symbol
		securityID = stock.NSECode
	}

	// For modes A and B, use the regular trade API
	req := TradeRequest{
		Symbol:          symbol,
		SecurityID:      securityID,
		Category:        "A",
		ExchangeSegment: exchangeSegment,
	}

	if mode == "B" {
		req.TransactionType = "SELL"
	}

	resp, err := CallTradeAPI(req)
	if err != nil {
		return fmt.Errorf("trade API error: %w", err)
	}
	fmt.Printf("Trade API response: %+v\n", resp)
	return nil
}



