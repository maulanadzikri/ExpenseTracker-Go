package models

import "time"

const (
	TRANSACTION_TYPE_INCOME  = "pemasukan"
	TRANSACTION_TYPE_OUTCOME = "pengeluaran"
)

type Transaction struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Type        string    `json:"type"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
}
