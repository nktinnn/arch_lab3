package db

import (
	"arch_lab3/services"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

func SaveRates(database *sql.DB, rates []services.ExchangeRate) error {
	if len(rates) == 0 {
		return nil
	}

	tx, err := database.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT INTO exchange_rates (currency, amount, code, rate, date)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (code, date) DO UPDATE SET rate = EXCLUDED.rate
	`)
	if err != nil {
		return fmt.Errorf("prepare stmt: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, r := range rates {
		if _, err = stmt.Exec(r.Currency, r.Amount, r.Code, r.Rate, r.Date.Format("2006-01-02")); err != nil {
			return fmt.Errorf("insert rate %s %s: %w", r.Code, r.Date.Format("2006-01-02"), err)
		}
	}

	return tx.Commit()
}

type RateStats struct {
	Min float64
	Max float64
	Avg float64
}

func GetReport(database *sql.DB, startDate, endDate time.Time, currencies []string) (map[string]RateStats, error) {
	query := `
		SELECT code, MIN(rate), MAX(rate), AVG(rate)
		FROM exchange_rates
		WHERE date >= $1 AND date <= $2
	`
	args := []any{startDate.Format("2006-01-02"), endDate.Format("2006-01-02")}

	if len(currencies) > 0 {
		placeholders := make([]string, len(currencies))
		for i, c := range currencies {
			placeholders[i] = fmt.Sprintf("$%d", len(args)+1)
			args = append(args, c)
		}
		query += " AND code IN (" + strings.Join(placeholders, ",") + ")"
	}

	query += " GROUP BY code"

	rows, err := database.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query report: %w", err)
	}
	defer func() { _ = rows.Close() }()

	result := make(map[string]RateStats)
	for rows.Next() {
		var code string
		var s RateStats
		if err = rows.Scan(&code, &s.Min, &s.Max, &s.Avg); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		result[code] = s
	}
	return result, rows.Err()
}
