package yahoofinance

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring, which need no network.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "yahoofinance" {
		t.Errorf("Scheme = %q, want yahoofinance", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "yahoofinance" {
		t.Errorf("Identity.Binary = %q, want yahoofinance", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct{ in, typ, id string }{
		{"AAPL", "quote", "AAPL"},
		{"tsla", "quote", "TSLA"},
		{"BTC-USD", "quote", "BTC-USD"},
		{"https://finance.yahoo.com/quote/AAPL", "quote", "AAPL"},
		{"https://finance.yahoo.com/quote/BTC-USD/", "quote", "BTC-USD"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("quote", "AAPL")
	want := "https://finance.yahoo.com/quote/AAPL"
	if err != nil || got != want {
		t.Errorf("Locate = (%q, %v), want (%q, nil)", got, err, want)
	}
}

// TestHostWiring mounts the driver in a kit Host and checks the round trip:
// a record mints to its URI and a bare id resolves back to the same URI.
func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	q := &Quote{Symbol: "AAPL", ShortName: "Apple Inc.", Price: 185.50, Currency: "USD"}
	u, err := h.Mint(q)
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	if want := "yahoofinance://quote/AAPL"; u.String() != want {
		t.Errorf("Mint = %q, want %q", u.String(), want)
	}

	got, err := h.ResolveOn("yahoofinance", "TSLA")
	if err != nil || got.String() != "yahoofinance://quote/TSLA" {
		t.Errorf("ResolveOn = (%q, %v), want yahoofinance://quote/TSLA", got.String(), err)
	}
}
