package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
	"zakaria-tajer/rulex-market-analytics/internal/finnhub/poller"
	"zakaria-tajer/rulex-market-analytics/internal/finnhub/ratio"
	"zakaria-tajer/rulex-market-analytics/internal/finnhub/symbols"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	apiKey := os.Getenv("FINNHUB_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "error: set FINNHUB_API_KEY environment variable")
		os.Exit(1)
	}

	// Use full S&P 500 universe (or swap in your own slice).
	symbols := symbols.DefaultSymbols()
	engine := ratio.New(symbols)

	fmt.Printf("Starting Finnhub poller for %d symbols...\n", len(symbols))
	fmt.Println("Press ENTER at any time to read the current DD Ratio. Ctrl-C to quit.")
	fmt.Println()

	// Start background polling — one symbol every ~1.1s to stay under 60 req/min.
	poller := poller.NewPoller(engine, apiKey, poller.DefaultConfig())
	poller.Start()
	defer poller.Stop()

	// Show progress every 30 seconds so you can see it filling up.
	go func() {
		for range time.Tick(30 * time.Second) {
			_, _, total := engine.Snapshot()
			fmt.Printf("[%s] %d / %d symbols loaded\n",
				time.Now().Format("15:04:05"), total, len(symbols))
		}
	}()

	_, _, total := engine.Snapshot()

	if total == 100 {

	}
	// On-demand: press ENTER to print the current DD Ratio.
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		ratio := engine.Ratio()
		bulls, bears, total := engine.Snapshot()

		fmt.Printf("\n──────────────────────────────\n")
		fmt.Printf("  DD Ratio : %.4f\n", ratio)
		fmt.Printf("  Bulls    : %d\n", bulls)
		fmt.Printf("  Bears    : %d\n", bears)
		fmt.Printf("  Tracked  : %d / %d\n", total, len(symbols))

		switch {
		case ratio >= 0.5:
			fmt.Println("  Signal   : Bullish breadth (majority above open)")
		default:
			fmt.Println("  Signal   : Bearish breadth (majority below open)")
		}
		fmt.Printf("──────────────────────────────\n\n")
		fmt.Println("Press ENTER again for next reading...")
	}
}
