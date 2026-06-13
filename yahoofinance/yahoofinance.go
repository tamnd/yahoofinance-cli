// Package yahoofinance is the library behind the yf command line:
// the HTTP client, request shaping, and the typed data models for Yahoo Finance.
//
// Two endpoints are used: the v8 chart endpoint for quotes and price history,
// and the v1 search endpoint for ticker lookups. Both are open and require no
// API key.
package yahoofinance

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://query1.finance.yahoo.com"

// DefaultUserAgent identifies the client to Yahoo Finance.
const DefaultUserAgent = "yf/dev (+https://github.com/tamnd/yahoofinance-cli)"

// Config holds constructor parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   defaultBaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   5,
		Timeout:   30 * time.Second,
	}
}

// Client talks to Yahoo Finance over HTTP.
type Client struct {
	http      *http.Client
	baseURL   string
	userAgent string
	rate      time.Duration
	retries   int

	last time.Time
}

// NewClient returns a Client configured from cfg.
func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	return &Client{
		http:      &http.Client{Timeout: cfg.Timeout},
		baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
		userAgent: cfg.UserAgent,
		rate:      cfg.Rate,
		retries:   cfg.Retries,
	}
}

// get fetches rawURL with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// getJSON fetches rawURL and JSON-decodes the response body into v.
func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

// Quote fetches a real-time quote for the given ticker symbol.
func (c *Client) Quote(ctx context.Context, symbol string) (Quote, error) {
	params := url.Values{}
	params.Set("interval", "1d")
	params.Set("range", "1d")
	rawURL := fmt.Sprintf("%s/v8/finance/chart/%s?%s", c.baseURL, url.PathEscape(symbol), params.Encode())

	var resp chartResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return Quote{}, err
	}
	if resp.Chart.Error != nil {
		return Quote{}, fmt.Errorf("yahoo finance: %s: %s", resp.Chart.Error.Code, resp.Chart.Error.Description)
	}
	if len(resp.Chart.Result) == 0 {
		return Quote{}, fmt.Errorf("no data for %s", symbol)
	}
	m := resp.Chart.Result[0].Meta
	price := m.RegularMarketPrice
	prev := m.PreviousClose
	if prev == 0 {
		prev = m.ChartPreviousClose
	}
	change := price - prev
	changePct := 0.0
	if prev != 0 {
		changePct = change / prev * 100
	}
	return Quote{
		Symbol:        m.Symbol,
		ShortName:     m.ShortName,
		Price:         price,
		PreviousClose: prev,
		Change:        change,
		ChangePercent: changePct,
		DayHigh:       m.RegularMarketDayHigh,
		DayLow:        m.RegularMarketDayLow,
		Volume:        m.RegularMarketVolume,
		MarketCap:     m.MarketCap,
		Week52High:    m.FiftyTwoWeekHigh,
		Week52Low:     m.FiftyTwoWeekLow,
		Currency:      m.Currency,
		Exchange:      m.ExchangeName,
	}, nil
}

// Search searches for ticker symbols matching query, returning at most limit results.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 10
	}
	params := url.Values{}
	params.Set("q", query)
	params.Set("quotesCount", fmt.Sprintf("%d", limit))
	params.Set("newsCount", "0")
	rawURL := fmt.Sprintf("%s/v1/finance/search?%s", c.baseURL, params.Encode())

	var resp searchResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	out := make([]SearchResult, 0, len(resp.Quotes))
	for _, q := range resp.Quotes {
		out = append(out, SearchResult{
			Symbol:    q.Symbol,
			ShortName: q.Shortname,
			Exchange:  q.ExchDisp,
			Type:      q.TypeDisp,
		})
	}
	return out, nil
}

// HistoryOptions controls a history request.
type HistoryOptions struct {
	Range    string // e.g. 1mo, 3mo, 1y
	Interval string // e.g. 1d, 1wk, 1mo
}

// History fetches OHLCV price history for the given symbol.
func (c *Client) History(ctx context.Context, symbol string, opts HistoryOptions) ([]HistoryPoint, error) {
	if opts.Range == "" {
		opts.Range = "1mo"
	}
	if opts.Interval == "" {
		opts.Interval = "1d"
	}
	params := url.Values{}
	params.Set("interval", opts.Interval)
	params.Set("range", opts.Range)
	rawURL := fmt.Sprintf("%s/v8/finance/chart/%s?%s", c.baseURL, url.PathEscape(symbol), params.Encode())

	var resp chartResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	if resp.Chart.Error != nil {
		return nil, fmt.Errorf("yahoo finance: %s: %s", resp.Chart.Error.Code, resp.Chart.Error.Description)
	}
	if len(resp.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data for %s", symbol)
	}
	result := resp.Chart.Result[0]
	sym := result.Meta.Symbol
	timestamps := result.Timestamp
	if len(result.Indicators.Quote) == 0 {
		return nil, fmt.Errorf("no quote indicators for %s", symbol)
	}
	q := result.Indicators.Quote[0]

	out := make([]HistoryPoint, 0, len(timestamps))
	for i, ts := range timestamps {
		pt := HistoryPoint{
			Symbol: sym,
			Date:   time.Unix(ts, 0).UTC().Format("2006-01-02"),
		}
		if i < len(q.Open) && q.Open[i] != nil {
			pt.Open = *q.Open[i]
		}
		if i < len(q.High) && q.High[i] != nil {
			pt.High = *q.High[i]
		}
		if i < len(q.Low) && q.Low[i] != nil {
			pt.Low = *q.Low[i]
		}
		if i < len(q.Close) && q.Close[i] != nil {
			pt.Close = *q.Close[i]
		}
		if i < len(q.Volume) && q.Volume[i] != nil {
			pt.Volume = *q.Volume[i]
		}
		out = append(out, pt)
	}
	return out, nil
}
