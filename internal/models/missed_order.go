package models

import "time"

type MissedOrder struct {
	Company    string
	ISIN       string
	OrderValue float64
	Revenue    float64
	Desc       string
	AnDate     time.Time
}
