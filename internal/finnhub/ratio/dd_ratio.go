package ratio

import "sync"

// Quote holds the open and current price for a single symbol.
type Quote struct {
	Symbol  string
	Open    float64
	Current float64
}

// IsBull returns true if the current price is above the open.
func (q Quote) IsBull() bool {
	return q.Current > q.Open
}

// Engine calculates the DD Ratio for a configured universe of symbols.
type Engine struct {
	mu      sync.RWMutex
	symbols map[string]struct{} // allowed universe
	quotes  map[string]Quote    // latest quotes
}

// New creates an Engine scoped to the given symbol universe.
// Pass DefaultSymbols() for the standard S&P 500 list.
func New(symbols []string) *Engine {
	e := &Engine{
		symbols: make(map[string]struct{}, len(symbols)),
		quotes:  make(map[string]Quote, len(symbols)),
	}
	for _, s := range symbols {
		e.symbols[s] = struct{}{}
	}
	return e
}

// Update records the latest open and current price for a symbol.
// Symbols not in the configured universe are silently ignored.
func (e *Engine) Update(symbol string, open, current float64) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, ok := e.symbols[symbol]; !ok {
		return
	}
	e.quotes[symbol] = Quote{Symbol: symbol, Open: open, Current: current}
}

// UpdateQuote is a convenience wrapper around Update.
func (e *Engine) UpdateQuote(q Quote) {
	e.Update(q.Symbol, q.Open, q.Current)
}

// Ratio returns the DD Ratio: the fraction of tracked symbols currently
// trading above their open price. Returns 0 if no quotes have been loaded.
//
//	ratio = bullCount / totalTracked   ∈ [0.0, 1.0]
func (e *Engine) Ratio() float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()

	total := len(e.quotes)
	if total == 0 {
		return 0
	}
	bulls := 0
	for _, q := range e.quotes {
		if q.IsBull() {
			bulls++
		}
	}
	return float64(bulls) / float64(total)
}

// Snapshot returns the current bull count, bear count, and total tracked.
func (e *Engine) Snapshot() (bulls, bears, total int) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, q := range e.quotes {
		if q.IsBull() {
			bulls++
		} else {
			bears++
		}
	}
	total = bulls + bears
	return bulls, bears, total
}

// Reset clears all loaded quotes (universe is preserved).
func (e *Engine) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.quotes = make(map[string]Quote, len(e.symbols))
}

// SetUniverse replaces the symbol universe and clears existing quotes.
func (e *Engine) SetUniverse(symbols []string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.symbols = make(map[string]struct{}, len(symbols))
	for _, s := range symbols {
		e.symbols[s] = struct{}{}
	}
	e.quotes = make(map[string]Quote, len(e.symbols))
}

// Universe returns the configured symbol list in an unspecified order.
func (e *Engine) Universe() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	out := make([]string, 0, len(e.symbols))
	for s := range e.symbols {
		out = append(out, s)
	}
	return out
}
