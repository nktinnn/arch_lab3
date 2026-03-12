package models

import "time"

type ExchangeRate struct {
	ID       uint      `gorm:"primaryKey"`
	Currency string    `gorm:"size:3;not null"`
	Amount   int       `gorm:"not null"`
	Code     string    `gorm:"size:3;not null"`
	Rate     float64   `gorm:"not null"`
	Date     time.Time `gorm:"not null;index"`
}
