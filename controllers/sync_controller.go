package controllers

import (
	"arch_lab3/db"
	"arch_lab3/services"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

func SyncDataHandler(database *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			StartDate  string `json:"startDate"`
			EndDate    string `json:"endDate"`
			Currencies string `json:"currencies"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		start, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			http.Error(w, "Invalid start date format", http.StatusBadRequest)
			return
		}

		end, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			http.Error(w, "Invalid end date format", http.StatusBadRequest)
			return
		}

		var currencies []string
		for _, c := range strings.Split(req.Currencies, ",") {
			if trimmed := strings.TrimSpace(strings.ToUpper(c)); trimmed != "" {
				currencies = append(currencies, trimmed)
			}
		}
		rates, err := services.FetchExchangeRates(start, end, currencies)
		if err != nil {
			http.Error(w, "Failed to fetch exchange rates: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if database != nil {
			if err = db.SaveRates(database, rates); err != nil {
				log.Printf("save rates error: %v", err)
				http.Error(w, "Failed to save rates: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}

		log.Printf("synced %d exchange rates for period %s to %s", len(rates), start.Format("2006-01-02"), end.Format("2006-01-02"))
		writeJSON(w, http.StatusOK, map[string]string{
			"message": fmt.Sprintf("Synchronization completed: %d records saved", len(rates)),
		})
	}
}
