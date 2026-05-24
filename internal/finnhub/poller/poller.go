package poller

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"zakaria-tajer/rulex-market-analytics/internal/finnhub/ratio"
)

const baseURL = "https://finnhub.io/api/v1/quote"

// Config controls poller behaviour.
type Config struct {
	// Interval between individual API calls (respects rate limit).
	Interval time.Duration

	// HTTPTimeout for each individual quote request.
	HTTPTimeout time.Duration
}

// DefaultConfig returns a conservative config that stays within the API rate limit.
func DefaultConfig() Config {
	return Config{
		Interval:    1100 * time.Millisecond, // ~54 req/min, safe margin
		HTTPTimeout: 5 * time.Second,
	}
}

type finnhubQuote struct {
	CurrentPrice float64 `json:"c"` // current price
	OpenPrice    float64 `json:"o"` // open price of the day
	// other fields omitted — we only need c and o
}

// Poller continuously polls REST quotes and feeds them into the engine.
type Poller struct {
	engine *ratio.Engine
	apiKey string
	cfg    Config
	client *http.Client

	cancel context.CancelFunc
	done   chan struct{}
}

// NewPoller creates a Poller bound to the given engine and API key.
func NewPoller(engine *ratio.Engine, apiKey string, cfg Config) *Poller {
	return &Poller{
		engine: engine,
		apiKey: apiKey,
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.HTTPTimeout},
		done:   make(chan struct{}),
	}
}

// Start launches the polling loop in a background goroutine.
// It cycles through all symbols in the engine's universe one by one,
// sleeping cfg.Interval between each call to respect the rate limit.
// Call Stop to shut it down cleanly.
func (p *Poller) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	go p.loop(ctx)
}

// Stop signals the poller to stop and waits for it to finish.
func (p *Poller) Stop() {
	if p.cancel != nil {
		p.cancel()
	}
	<-p.done
}

// loop is the main polling goroutine.
func (p *Poller) loop(ctx context.Context) {
	defer close(p.done)

	symbols := p.engine.Universe()

	for {
		for _, sym := range symbols {
			select {
			case <-ctx.Done():
				return
			default:
			}

			q, err := p.fetchQuote(ctx, sym)
			if err != nil {
				// Log and continue; transient errors shouldn't kill the loop.
				fmt.Printf("[ddratio/finnhub] fetch %s: %v\n", sym, err)
			} else if q.OpenPrice > 0 {
				// Only update if we have a valid open (market may be pre-open)
				p.engine.Update(sym, q.OpenPrice, q.CurrentPrice)
			}

			// Rate-limit sleep — also responds to cancellation.
			select {
			case <-ctx.Done():
				return
			case <-time.After(p.cfg.Interval):
			}
		}
	}
}

// fetchQuote calls the GET /quote endpoint for a single symbol.
func (p *Poller) fetchQuote(ctx context.Context, symbol string) (finnhubQuote, error) {
	url := fmt.Sprintf("%s?symbol=%s&token=%s", baseURL, symbol, p.apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return finnhubQuote{}, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return finnhubQuote{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return finnhubQuote{}, fmt.Errorf("HTTP %d for symbol %s", resp.StatusCode, symbol)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return finnhubQuote{}, err
	}

	var q finnhubQuote
	if err := json.Unmarshal(body, &q); err != nil {
		return finnhubQuote{}, fmt.Errorf("decode: %w", err)
	}

	return q, nil
}
