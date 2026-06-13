package yahoofinance_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/yahoofinance-cli/yahoofinance"
)

func newTestClient(baseURL string) *yahoofinance.Client {
	cfg := yahoofinance.DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Rate = 0
	return yahoofinance.NewClient(cfg)
}

func TestGetSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(`{"quotes":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.Search(context.Background(), "test", 5)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"quotes":[]}`))
	}))
	defer srv.Close()

	cfg := yahoofinance.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := yahoofinance.NewClient(cfg)

	start := time.Now()
	_, err := c.Search(context.Background(), "test", 5)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestQuote(t *testing.T) {
	payload := map[string]any{
		"chart": map[string]any{
			"result": []any{
				map[string]any{
					"meta": map[string]any{
						"symbol":                "AAPL",
						"currency":              "USD",
						"exchangeName":          "NMS",
						"shortName":             "Apple Inc.",
						"regularMarketPrice":    227.52,
						"previousClose":         226.51,
						"regularMarketDayHigh":  228.37,
						"regularMarketDayLow":   226.19,
						"regularMarketVolume":   int64(28000000),
						"fiftyTwoWeekHigh":      260.1,
						"fiftyTwoWeekLow":       164.075,
						"marketCap":             int64(3400000000000),
					},
					"timestamp":  []int64{},
					"indicators": map[string]any{"quote": []any{}},
				},
			},
		},
	}
	body, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	q, err := c.Quote(context.Background(), "AAPL")
	if err != nil {
		t.Fatal(err)
	}
	if q.Symbol != "AAPL" {
		t.Errorf("Symbol = %q, want AAPL", q.Symbol)
	}
	if q.Price != 227.52 {
		t.Errorf("Price = %v, want 227.52", q.Price)
	}
	if q.Currency != "USD" {
		t.Errorf("Currency = %q, want USD", q.Currency)
	}
	// Change = 227.52 - 226.51 = 1.01
	want := 227.52 - 226.51
	if diff := q.Change - want; diff > 0.001 || diff < -0.001 {
		t.Errorf("Change = %v, want ~%v", q.Change, want)
	}
}

func TestSearch(t *testing.T) {
	payload := map[string]any{
		"quotes": []any{
			map[string]any{
				"symbol":    "AAPL",
				"shortname": "Apple Inc.",
				"exchDisp":  "NASDAQ",
				"typeDisp":  "Equity",
			},
			map[string]any{
				"symbol":    "AAPL.BA",
				"shortname": "Apple Inc.",
				"exchDisp":  "Buenos Aires",
				"typeDisp":  "Equity",
			},
		},
	}
	body, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "" {
			t.Error("search request missing q param")
		}
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	results, err := c.Search(context.Background(), "Apple", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].Symbol != "AAPL" {
		t.Errorf("results[0].Symbol = %q, want AAPL", results[0].Symbol)
	}
}

func TestHistory(t *testing.T) {
	open1, high1, low1, close1 := 220.0, 225.0, 218.0, 223.0
	vol1 := int64(10000000)
	open2, high2, low2, close2 := 223.0, 228.0, 222.0, 227.52
	vol2 := int64(12000000)

	payload := map[string]any{
		"chart": map[string]any{
			"result": []any{
				map[string]any{
					"meta": map[string]any{
						"symbol": "AAPL",
					},
					"timestamp": []int64{1700000000, 1700086400},
					"indicators": map[string]any{
						"quote": []any{
							map[string]any{
								"open":   []*float64{&open1, &open2},
								"high":   []*float64{&high1, &high2},
								"low":    []*float64{&low1, &low2},
								"close":  []*float64{&close1, &close2},
								"volume": []*int64{&vol1, &vol2},
							},
						},
					},
				},
			},
		},
	}
	body, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	pts, err := c.History(context.Background(), "AAPL", yahoofinance.HistoryOptions{Range: "1mo", Interval: "1d"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != 2 {
		t.Fatalf("got %d points, want 2", len(pts))
	}
	if pts[0].Symbol != "AAPL" {
		t.Errorf("pts[0].Symbol = %q, want AAPL", pts[0].Symbol)
	}
	if pts[0].Close != 223.0 {
		t.Errorf("pts[0].Close = %v, want 223.0", pts[0].Close)
	}
	if pts[1].Close != 227.52 {
		t.Errorf("pts[1].Close = %v, want 227.52", pts[1].Close)
	}
	// Dates should be formatted as 2006-01-02
	if len(pts[0].Date) != 10 {
		t.Errorf("pts[0].Date = %q, expected YYYY-MM-DD", pts[0].Date)
	}
}
