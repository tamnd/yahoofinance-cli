package yahoofinance

import (
	"context"
	"fmt"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// Host is the public-facing hostname for Yahoo Finance, used as the URI scheme
// host and for URL construction.
const Host = "finance.yahoo.com"

// domain.go exposes yahoofinance as a kit Domain: a driver that a multi-domain
// host enables with a single blank import:
//
//	import _ "github.com/tamnd/yahoofinance-cli/yahoofinance"
//
// The init below registers it; the host then dereferences yahoofinance:// URIs
// by routing to the operations Register installs. The same Domain also builds
// the standalone binary, so the binary and a host share one source of truth.
func init() { kit.Register(Domain{}) }

// Domain is the yahoofinance kit driver. It carries no state.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "yahoofinance",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "yahoofinance",
			Short:  "A command line for Yahoo Finance stock quotes.",
			Long: `A command line for Yahoo Finance. Look up stock quotes by symbol. No API key required.

yahoofinance reads public Yahoo Finance data over plain HTTPS, shapes it into
clean records, and prints output that pipes into the rest of your tools. No API
key, nothing to run alongside it.`,
			Site: "https://" + Host,
			Repo: "https://github.com/tamnd/yahoofinance-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "quote",
		Group:   "market",
		Single:  true,
		URIType: "quote",
		Summary: "Get stock quote",
		Args:    []kit.Arg{{Name: "symbol", Help: "stock symbol (e.g. AAPL, TSLA, BTC-USD)"}},
	}, getQuote)
}

// newClient builds the Client from the kit-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type quoteIn struct {
	Symbol string  `kit:"arg" help:"stock symbol (e.g. AAPL, TSLA, BTC-USD)"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func getQuote(ctx context.Context, in quoteIn, emit func(*Quote) error) error {
	sym := strings.ToUpper(strings.TrimSpace(in.Symbol))
	q, err := in.Client.Quote(ctx, sym)
	if err != nil {
		return mapErr(err)
	}
	return emit(&q)
}

// --- Resolver: the URI-native string functions, pure and network-free ---

// Classify turns a symbol or a full finance.yahoo.com quote URL into the
// canonical (type, id) pair.
func (Domain) Classify(input string) (uriType, id string, err error) {
	sym := symbolFrom(input)
	if sym == "" {
		return "", "", errs.Usage("unrecognized Yahoo Finance reference: %q", input)
	}
	return "quote", sym, nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "quote":
		return fmt.Sprintf("https://%s/quote/%s", Host, id), nil
	default:
		return "", errs.Usage("yahoofinance has no resource type %q", uriType)
	}
}

// --- helpers ---

// symbolFrom extracts a ticker symbol from any accepted input: a bare symbol,
// or a full finance.yahoo.com quote URL.
func symbolFrom(input string) string {
	input = strings.TrimSpace(input)
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		parts := strings.Split(strings.TrimRight(input, "/"), "/")
		for i, p := range parts {
			if p == "quote" && i+1 < len(parts) {
				return strings.ToUpper(parts[i+1])
			}
		}
		return ""
	}
	sym := strings.ToUpper(strings.Trim(input, "/"))
	if sym == "" {
		return ""
	}
	return sym
}

// mapErr converts a library error into the kit error kind that carries the
// right exit code.
func mapErr(err error) error {
	return err
}
