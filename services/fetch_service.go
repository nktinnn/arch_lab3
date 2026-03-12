package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

const frankfurterBase = "https://api.frankfurter.app"

type ExchangeRate struct {
	Currency string    `json:"currency"`
	Amount   int       `json:"amount"`
	Code     string    `json:"code"`
	Rate     float64   `json:"rate"`
	Date     time.Time `json:"date"`
}

type frankfurterResponse struct {
	Amount float64                       `json:"amount"`
	Base   string                        `json:"base"`
	Date   string                        `json:"date"`
	Rates  map[string]float64            `json:"rates"`
	Dates  map[string]map[string]float64 `json:"dates"`
}

type frankfurterRangeResponse struct {
	Amount float64                       `json:"amount"`
	Base   string                        `json:"base"`
	Rates  map[string]map[string]float64 `json:"rates"`
}

func FetchExchangeRates(startDate, endDate time.Time, currencies []string) ([]ExchangeRate, error) {
	currencyCodes := buildCurrencyCodes(currencies)

	client := &http.Client{Timeout: 30 * time.Second}

	if startDate.Equal(endDate) {
		return fetchSingleDay(client, startDate, currencyCodes)
	}
	return fetchRange(client, startDate, endDate, currencyCodes)
}

func buildCurrencyCodes(currencies []string) []string {
	seen := map[string]struct{}{}
	var codes []string
	for _, c := range currencies {
		code := strings.TrimSpace(strings.ToUpper(c))
		if code != "" && code != "CZK" {
			if _, ok := seen[code]; !ok {
				seen[code] = struct{}{}
				codes = append(codes, code)
			}
		}
	}
	return codes
}

func buildURL(path string, currencyCodes []string) string {
	u := fmt.Sprintf("%s/%s?from=CZK", frankfurterBase, path)
	if len(currencyCodes) > 0 {
		u += "&to=" + strings.Join(currencyCodes, ",")
	}
	return u
}

func fetchSingleDay(client *http.Client, date time.Time, currencyCodes []string) ([]ExchangeRate, error) {
	dateStr := date.Format("2006-01-02")
	url := buildURL(dateStr, currencyCodes)

	body, err := doRequest(client, url)
	if err != nil {
		log.Printf("skip date %s: %v", dateStr, err)
		return nil, nil
	}

	var resp frankfurterResponse
	if err = json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse response for %s: %v", dateStr, err)
	}

	parsedDate, err := time.Parse("2006-01-02", resp.Date)
	if err != nil {
		parsedDate = date
	}

	return ratesToSlice(resp.Rates, parsedDate), nil
}

func fetchRange(client *http.Client, startDate, endDate time.Time, currencyCodes []string) ([]ExchangeRate, error) {
	path := fmt.Sprintf("%s..%s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	url := buildURL(path, currencyCodes)

	body, err := doRequest(client, url)
	if err != nil {
		log.Printf("range fetch failed (%v), falling back to day-by-day", err)
		return fetchDayByDay(client, startDate, endDate, currencyCodes)
	}

	var resp frankfurterRangeResponse
	if err = json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse range response: %v", err)
	}

	var allRates []ExchangeRate
	for dateStr, ratesMap := range resp.Rates {
		d, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		allRates = append(allRates, ratesToSlice(ratesMap, d)...)
	}
	return allRates, nil
}

func fetchDayByDay(client *http.Client, startDate, endDate time.Time, currencyCodes []string) ([]ExchangeRate, error) {
	var allRates []ExchangeRate
	for date := startDate; !date.After(endDate); date = date.AddDate(0, 0, 1) {
		if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
			continue
		}
		rates, err := fetchSingleDay(client, date, currencyCodes)
		if err != nil {
			log.Printf("skip %s: %v", date.Format("2006-01-02"), err)
			continue
		}
		allRates = append(allRates, rates...)
	}
	return allRates, nil
}

func ratesToSlice(ratesMap map[string]float64, date time.Time) []ExchangeRate {
	var result []ExchangeRate
	for code, rate := range ratesMap {
		result = append(result, ExchangeRate{
			Currency: code,
			Amount:   1,
			Code:     code,
			Rate:     rate,
			Date:     date,
		})
	}
	return result
}

func doRequest(client *http.Client, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}

	var buf []byte
	tmp := make([]byte, 4096)
	for {
		n, readErr := resp.Body.Read(tmp)
		buf = append(buf, tmp[:n]...)
		if readErr != nil {
			break
		}
	}
	return buf, nil
}
