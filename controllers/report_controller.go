package controllers

import (
	"arch_lab3/db"
	"database/sql"
	"net/http"
	"strings"
	"time"
)

type ReportData struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
	Avg float64 `json:"avg"`
}

func GetReportHandler(database *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		startDateStr := r.URL.Query().Get("startDate")
		endDateStr := r.URL.Query().Get("endDate")
		currenciesStr := r.URL.Query().Get("currencies")

		if startDateStr == "" || endDateStr == "" {
			http.Error(w, "Missing required parameters", http.StatusBadRequest)
			return
		}

		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			http.Error(w, "Invalid start date format", http.StatusBadRequest)
			return
		}

		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			http.Error(w, "Invalid end date format", http.StatusBadRequest)
			return
		}

		var currencies []string
		if currenciesStr != "" {
			for _, curr := range strings.Split(currenciesStr, ",") {
				if trimmed := strings.TrimSpace(strings.ToUpper(curr)); trimmed != "" {
					currencies = append(currencies, trimmed)
				}
			}
		}

		if database == nil {
			http.Error(w, "Database not available", http.StatusServiceUnavailable)
			return
		}

		stats, err := db.GetReport(database, startDate, endDate, currencies)
		if err != nil {
			http.Error(w, "Failed to get report: "+err.Error(), http.StatusInternalServerError)
			return
		}

		report := make(map[string]ReportData, len(stats))
		for code, s := range stats {
			report[code] = ReportData{Min: s.Min, Max: s.Max, Avg: s.Avg}
		}

		writeJSON(w, http.StatusOK, report)
	}
}
