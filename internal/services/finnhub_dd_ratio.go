package services

import (
	"os"
	"sync"
	"time"
	"zakaria-tajer/rulex-market-analytics/internal/finnhub/poller"
	"zakaria-tajer/rulex-market-analytics/internal/finnhub/ratio"
	"zakaria-tajer/rulex-market-analytics/internal/finnhub/symbols"
	"zakaria-tajer/rulex-market-analytics/internal/options/types"
)

type FinnhubService struct {
	mu        sync.Mutex
	engine    *ratio.Engine
	poller    *poller.Poller
	universe  []string
	startedAt time.Time
}

const minLoadedForCompletePct = 0.98

func NewFinnhubService() *FinnhubService {
	return &FinnhubService{}
}

func (fn *FinnhubService) DDRatios(apiKey string) types.DDRatioResponseBody {
	return fn.ddRatios(apiKey, false)
}

func (fn *FinnhubService) ResetDDRatios(apiKey string) types.DDRatioResponseBody {
	return fn.ddRatios(apiKey, true)
}

func (fn *FinnhubService) ddRatios(apiKey string, reset bool) types.DDRatioResponseBody {
	if apiKey == "" {
		apiKey = os.Getenv("FINNHUB_API_KEY")
	}
	if apiKey == "" {
		return types.DDRatioResponseBody{
			Done:  "error",
			Error: "FINNHUB_API_KEY not configured",
		}
	}

	if reset {
		fn.restart(apiKey)
	} else {
		fn.ensureStarted(apiKey)
	}

	engine, universe, startedAt := fn.snapshotState()
	if engine == nil {
		return types.DDRatioResponseBody{
			Done:  "error",
			Error: "finnhub breadth engine unavailable",
		}
	}

	bulls, bears, total := engine.Snapshot()
	done := "no"
	completeAt := universe
	if universe > 0 {
		completeAt = int(float64(universe)*minLoadedForCompletePct + 0.5)
	}
	if total >= completeAt {
		done = "yes"
	}

	return types.DDRatioResponseBody{
		Total:     total,
		Bulls:     bulls,
		Bears:     bears,
		Universe:  universe,
		DDRatio:   engine.Ratio(),
		Done:      done,
		StartedAt: startedAt,
		UpdatedAt: time.Now(),
	}
}

func (fn *FinnhubService) ensureStarted(apiKey string) {
	fn.mu.Lock()
	defer fn.mu.Unlock()

	if fn.poller != nil {
		return
	}

	fn.universe = symbols.DefaultSymbols()
	fn.engine = ratio.New(fn.universe)
	fn.poller = poller.NewPoller(fn.engine, apiKey, poller.DefaultConfig())
	fn.startedAt = time.Now()
	fn.poller.Start()
}

func (fn *FinnhubService) restart(apiKey string) {
	universe := symbols.DefaultSymbols()
	engine := ratio.New(universe)
	nextPoller := poller.NewPoller(engine, apiKey, poller.DefaultConfig())

	fn.mu.Lock()
	prevPoller := fn.poller
	fn.universe = universe
	fn.engine = engine
	fn.poller = nextPoller
	fn.startedAt = time.Now()
	fn.mu.Unlock()

	if prevPoller != nil {
		prevPoller.Stop()
	}

	nextPoller.Start()
}

func (fn *FinnhubService) snapshotState() (*ratio.Engine, int, time.Time) {
	fn.mu.Lock()
	defer fn.mu.Unlock()

	return fn.engine, len(fn.universe), fn.startedAt
}
