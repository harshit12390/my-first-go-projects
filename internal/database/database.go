package database

import "order-book-signal/internal/models"

func GetMissedOrdersBetween(start, end interface{}) ([]models.MissedOrder, error) {

	return []models.MissedOrder{
		{
			Company:    "ritik Ltd",
			ISIN:       "INE123A01016",
			OrderValue: 20.0,
			Revenue:    110.0,
			Desc:       "Quarterly announcement",
		},
	}, nil
}
