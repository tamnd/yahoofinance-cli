package yahoofinance

// Quote is the record emitted for a stock quote.
type Quote struct {
	Symbol        string  `json:"symbol"         kit:"id" table:"symbol"`
	ShortName     string  `json:"short_name"              table:"name"`
	Price         float64 `json:"price"                   table:"price"`
	PreviousClose float64 `json:"previous_close"          table:"prev_close"`
	Change        float64 `json:"change"                  table:"change"`
	ChangePercent float64 `json:"change_percent"          table:"change%"`
	DayHigh       float64 `json:"day_high"                table:"high"`
	DayLow        float64 `json:"day_low"                 table:"low"`
	Volume        int64   `json:"volume"                  table:"volume"`
	MarketCap     int64   `json:"market_cap"              table:"market_cap"`
	Week52High    float64 `json:"week52_high"             table:"52w_high"`
	Week52Low     float64 `json:"week52_low"              table:"52w_low"`
	Currency      string  `json:"currency"                table:"currency"`
	Exchange      string  `json:"exchange"                table:"exchange"`
}

// SearchResult is the record emitted for a ticker search result.
type SearchResult struct {
	Symbol    string `json:"symbol"`
	ShortName string `json:"short_name"`
	Exchange  string `json:"exchange"`
	Type      string `json:"type"`
}

// HistoryPoint is a single OHLCV candle in price history.
type HistoryPoint struct {
	Symbol string  `json:"symbol"`
	Date   string  `json:"date"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
}

// ─── wire types ──────────────────────────────────────────────────────────────

type chartResponse struct {
	Chart struct {
		Result []chartResult `json:"result"`
		Error  *struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

type chartResult struct {
	Meta struct {
		Symbol               string  `json:"symbol"`
		Currency             string  `json:"currency"`
		ExchangeName         string  `json:"exchangeName"`
		ShortName            string  `json:"shortName"`
		RegularMarketPrice   float64 `json:"regularMarketPrice"`
		PreviousClose        float64 `json:"previousClose"`
		ChartPreviousClose   float64 `json:"chartPreviousClose"`
		RegularMarketDayHigh float64 `json:"regularMarketDayHigh"`
		RegularMarketDayLow  float64 `json:"regularMarketDayLow"`
		RegularMarketVolume  int64   `json:"regularMarketVolume"`
		FiftyTwoWeekHigh     float64 `json:"fiftyTwoWeekHigh"`
		FiftyTwoWeekLow      float64 `json:"fiftyTwoWeekLow"`
		MarketCap            int64   `json:"marketCap"`
	} `json:"meta"`
	Timestamp  []int64 `json:"timestamp"`
	Indicators struct {
		Quote []struct {
			Open   []*float64 `json:"open"`
			High   []*float64 `json:"high"`
			Low    []*float64 `json:"low"`
			Close  []*float64 `json:"close"`
			Volume []*int64   `json:"volume"`
		} `json:"quote"`
	} `json:"indicators"`
}

type searchResponse struct {
	Quotes []searchQuote `json:"quotes"`
}

type searchQuote struct {
	Symbol    string `json:"symbol"`
	Shortname string `json:"shortname"`
	ExchDisp  string `json:"exchDisp"`
	TypeDisp  string `json:"typeDisp"`
}
