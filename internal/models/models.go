package models

import (
	"time"
)

// Stock represents the main stocks table
type Stock struct {
	// Primary Identifier (Stable)
	CompanyCode string `gorm:"primaryKey;column:company_code;type:varchar(20)"`

	// Market Identifiers (Can change)
	Symbol       string `gorm:"column:symbol;type:varchar(20);index"`
	StreamSymbol string `gorm:"column:stream_symbol;type:varchar(20);index"`
	ISIN         string `gorm:"column:isin;type:varchar(12);index"`
	BSECode      string `gorm:"column:bse_code;type:varchar(10);index"`
	NSECode      string `gorm:"column:nse_code;type:varchar(20);index"`
	CompanyName  string `gorm:"column:company_name;type:varchar(255);not null"`

	// Basic Info
	Sector            string     `gorm:"column:sector;type:varchar(100);index"`
	Industry          string     `gorm:"column:industry;type:varchar(100)"`
	FaceValue         float64    `gorm:"column:face_value;type:decimal(10,2)"`
	ListingDate       *time.Time `gorm:"column:listing_date;type:date"`
	InstrumentQuality int        `gorm:"column:instrument_quality;type:int"`
	// Current Market Data
	CurrentPrice  float64 `gorm:"column:current_price;type:decimal(10,2)"`
	PreviousClose float64 `gorm:"column:previous_close;type:decimal(10,2)"`
	ChangeAmount  float64 `gorm:"column:change_amount;type:decimal(10,2)"`
	ChangePercent float64 `gorm:"column:change_percent;type:decimal(5,2)"`

	// Daily Price Range
	DayHigh float64 `gorm:"column:day_high;type:decimal(10,2);index"`
	DayLow  float64 `gorm:"column:day_low;type:decimal(10,2);index"`
	DayOpen float64 `gorm:"column:day_open;type:decimal(10,2)"`

	// Weekly Price Range (Last 7 days)
	WeekHigh          float64 `gorm:"column:week_high;type:decimal(10,2);index"`
	WeekLow           float64 `gorm:"column:week_low;type:decimal(10,2);index"`
	WeekOpen          float64 `gorm:"column:week_open;type:decimal(10,2)"`
	WeekChangePercent float64 `gorm:"column:week_change_percent;type:decimal(5,2)"`

	// Monthly Price Range (Last 30 days)
	MonthHigh          float64 `gorm:"column:month_high;type:decimal(10,2);index"`
	MonthLow           float64 `gorm:"column:month_low;type:decimal(10,2);index"`
	MonthOpen          float64 `gorm:"column:month_open;type:decimal(10,2)"`
	MonthChangePercent float64 `gorm:"column:month_change_percent;type:decimal(5,2)"`

	// 52-Week Price Range
	WeekHigh52 float64 `gorm:"column:week_high_52;type:decimal(10,2)"`
	WeekLow52  float64 `gorm:"column:week_low_52;type:decimal(10,2)"`

	// Volume & Liquidity
	Volume               int64   `gorm:"column:volume;type:bigint;index"`
	AvgVolume30D         int64   `gorm:"column:avg_volume_30d;type:bigint"`
	MarketCapCr          float64 `gorm:"column:market_cap_cr;type:decimal(15,2);index"`
	FreeFloatMarketCapCr float64 `gorm:"column:free_float_market_cap_cr;type:decimal(15,2)"`

	// Technical Indicators
	RSI14           float64 `gorm:"column:rsi_14;type:decimal(5,2)"`
	MACD            float64 `gorm:"column:macd;type:decimal(10,4)"`
	MACDSignal      float64 `gorm:"column:macd_signal;type:decimal(10,4)"`
	BollingerUpper  float64 `gorm:"column:bollinger_upper;type:decimal(10,2)"`
	BollingerLower  float64 `gorm:"column:bollinger_lower;type:decimal(10,2)"`
	BollingerMiddle float64 `gorm:"column:bollinger_middle;type:decimal(10,2)"`

	// Fundamental Ratios
	PERatio      float64 `gorm:"column:pe_ratio;type:decimal(8,2);index"`
	PBRatio      float64 `gorm:"column:pb_ratio;type:decimal(8,2)"`
	EVEBITDA     float64 `gorm:"column:ev_ebitda;type:decimal(8,2)"`
	ROE          float64 `gorm:"column:roe;type:decimal(8,2)"`
	ROCE         float64 `gorm:"column:roce;type:decimal(8,2)"`
	DebtToEquity float64 `gorm:"column:debt_to_equity;type:decimal(8,2)"`
	CurrentRatio float64 `gorm:"column:current_ratio;type:decimal(8,2)"`

	// Financial Data (TTM/Annual)
	RevenueCr         float64 `gorm:"column:revenue_cr;type:decimal(15,2)"`
	NetProfitCr       float64 `gorm:"column:net_profit_cr;type:decimal(15,2)"`
	OperatingProfitCr float64 `gorm:"column:operating_profit_cr;type:decimal(15,2)"`
	TotalAssetsCr     float64 `gorm:"column:total_assets_cr;type:decimal(15,2)"`
	TotalDebtCr       float64 `gorm:"column:total_debt_cr;type:decimal(15,2)"`
	CashEquivalentsCr float64 `gorm:"column:cash_equivalents_cr;type:decimal(15,2)"`

	// Dividend Info
	DividendYield    float64 `gorm:"column:dividend_yield;type:decimal(5,2)"`
	DividendPerShare float64 `gorm:"column:dividend_per_share;type:decimal(8,2)"`
	PayoutRatio      float64 `gorm:"column:payout_ratio;type:decimal(5,2)"`

	// Ownership Pattern
	PromoterHolding float64 `gorm:"column:promoter_holding;type:decimal(5,2)"`
	FIIHolding      float64 `gorm:"column:fii_holding;type:decimal(5,2)"`
	DIIHolding      float64 `gorm:"column:dii_holding;type:decimal(5,2)"`
	PublicHolding   float64 `gorm:"column:public_holding;type:decimal(5,2)"`

	// Index Memberships (Boolean flags)
	IsNifty50  bool `gorm:"column:is_nifty50;default:false"`
	IsSensex   bool `gorm:"column:is_sensex;default:false"`
	IsNifty100 bool `gorm:"column:is_nifty100;default:false"`
	IsNifty500 bool `gorm:"column:is_nifty500;default:false"`
	IsBSE100   bool `gorm:"column:is_bse100;default:false"`
	IsBSE500   bool `gorm:"column:is_bse500;default:false"`

	// Status & Metadata
	IsActive    bool      `gorm:"column:is_active;default:true"`
	IsSuspended bool      `gorm:"column:is_suspended;default:false"`
	LastUpdated time.Time `gorm:"column:last_updated;autoUpdateTime;index"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`

	// Relationships
	StockPrices        []StockPrice        `gorm:"foreignKey:CompanyCode;references:CompanyCode"`
	OrderAnnouncements []OrderAnnouncement `gorm:"foreignKey:CompanyCode;references:CompanyCode"`
	ConcallTranscripts []ConcallTranscript `gorm:"foreignKey:CompanyCode;references:CompanyCode"`
	LotSize            int                 `gorm:"column:lot_size;type:int"`
}

// TableName specifies the table name for Stock
func (Stock) TableName() string {
	return "stocks"
}

// StockPrice represents the stock_prices table
type StockPrice struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"`
	CompanyCode string    `gorm:"column:company_code;type:varchar(20);index"`
	Date        time.Time `gorm:"column:date;type:date;index"`
	OpenPrice   float64   `gorm:"column:open_price;type:decimal(10,2)"`
	HighPrice   float64   `gorm:"column:high_price;type:decimal(10,2)"`
	LowPrice    float64   `gorm:"column:low_price;type:decimal(10,2)"`
	ClosePrice  float64   `gorm:"column:close_price;type:decimal(10,2)"`
	Volume      int64     `gorm:"column:volume;type:bigint"`
	TurnoverCr  float64   `gorm:"column:turnover_cr;type:decimal(15,2)"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`

	// Relationship
	Stock Stock `gorm:"foreignKey:CompanyCode;references:CompanyCode"`
}

// TableName specifies the table name for StockPrice
func (StockPrice) TableName() string {
	return "stock_prices"
}

// OrderAnnouncement represents the order_announcements table
type OrderAnnouncement struct {
	ID               uint      `gorm:"primaryKey;autoIncrement"`
	CompanyCode      string    `gorm:"column:company_code;type:varchar(20);index"`
	AnnouncementDate time.Time `gorm:"column:announcement_date;type:date;index"`
	OrderValueCr     float64   `gorm:"column:order_value_cr;type:decimal(15,2);index"`
	OrderType        string    `gorm:"column:order_type;type:varchar(100)"`
	ClientName       string    `gorm:"column:client_name;type:varchar(255)"`
	Description      string    `gorm:"column:description;type:text"`
	PDFURL           string    `gorm:"column:pdf_url;type:varchar(500)"`
	Source           string    `gorm:"column:source;type:varchar(50)"`
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime"`

	// Relationship
	Stock Stock `gorm:"foreignKey:CompanyCode;references:CompanyCode"`
}

// TableName specifies the table name for OrderAnnouncement
func (OrderAnnouncement) TableName() string {
	return "order_announcements"
}

// ConcallTranscript represents the concall_transcripts table
type ConcallTranscript struct {
	ID             uint      `gorm:"primaryKey;autoIncrement"`
	CompanyCode    string    `gorm:"column:company_code;type:varchar(20);index"`
	Quarter        string    `gorm:"column:quarter;type:varchar(10);index"`
	TranscriptDate time.Time `gorm:"column:transcript_date;type:date;index"`
	PDFURL         string    `gorm:"column:pdf_url;type:varchar(500)"`
	FilePath       string    `gorm:"column:file_path;type:varchar(500)"`
	KeyHighlights  string    `gorm:"column:key_highlights;type:text"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`

	// Relationship
	Stock Stock `gorm:"foreignKey:CompanyCode;references:CompanyCode"`
}

// TableName specifies the table name for ConcallTranscript
func (ConcallTranscript) TableName() string {
	return "concall_transcripts"
}

// BSEAnalysisRun represents a run of the BSE analysis job    
type BSEAnalysisRun struct {
	ID                 uint      `gorm:"primaryKey"`
	RunTime            time.Time `gorm:"index"`
	Notes              string
	TotalAnnouncements int
	ProcessedCount     int
	ErrorCount         int
	Status             string
	ErrorMessage       string
	ResponseData       string
	ProcessingTimeMs   int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// BSEBacktestResult represents a backtest result for a BSE order announcement
type BSEBacktestResult struct {
	ID               uint      `gorm:"primaryKey"`
	ScripCode        string    `gorm:"index"`
	CompanyName      string    `gorm:"index"`
	AnnouncementTime time.Time `gorm:"index"`
	PriceAtAnnounce  float64   `gorm:"column:price_at_announce"`
	Price2MinLater   float64   `gorm:"column:price_2min_later"`
	PriceAtAnn       float64   `gorm:"-"` // Legacy field, use PriceAtAnnounce
	PriceAfter2Min   float64   `gorm:"-"` // Legacy field, use Price2MinLater
	PercentChange    float64   `gorm:"column:percent_change"`
	MovePercent      float64   `gorm:"-"` // Legacy field, use PercentChange
	RawJSON          string    `gorm:"type:text"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// OrderOHLCVBar stores 5s OHLCV bars for an order
type OrderOHLCVBar struct {
	ID           uint      `gorm:"primaryKey"`
	OrderID      uint      `gorm:"index:idx_order_symbol_time,unique"`
	StreamSymbol string    `gorm:"index:idx_order_symbol_time,unique"`
	BarTime      time.Time `gorm:"index:idx_order_symbol_time,unique"`
	Open         float64
	High         float64
	Low          float64
	Close        float64
	Volume       int64
	IntervalSec  int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// OrderSignal tracks order signals to prevent duplicates
type OrderSignal struct {
	ID               uint      `gorm:"primaryKey"`
	ScripCode        string    `gorm:"index"`
	AnnouncementTime time.Time `gorm:"index"`
	SignalSentTime   time.Time
	SignalSentStatus string `gorm:"index"` // "sent", "failed", "pending"
	OrderValue       float64
	OrderType        string // "buy", "sell"
	ResponseData     string // API response from order placement
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// AssetAPIResponse represents the response from the assets API
type AssetAPIResponse struct {
	ID            int64   `json:"id"`
	BSECode       string  `json:"bse_code"`
	NSESymbol     string  `json:"nse_symbol"`
	CompanyName   string  `json:"company_name"`
	ISIN          string  `json:"isin"`
	CurrentPrice  float64 `json:"current_price"`
	IsOrderSignal int     `json:"is_order_signal"`
	// Add other fields as needed
}

type MissedOrder struct {
	ID          uint   `gorm:"primaryKey"`
	ISIN        string `gorm:"index"`
	Company     string
	MarketCap   float64
	Revenue     float64
	OrderValue  float64
	FileName    string
	AnDate      string
	Desc        string
	ImpactLevel string
	CreatedAt   time.Time
}
