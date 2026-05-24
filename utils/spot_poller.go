package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

type spotResult struct {
	Count int `json:"count"`
	Total int `json:"total"`
	Data  []struct {
		Raw struct {
			LastPrice float64 `json:"lastPrice"`
		} `json:"raw"`
	} `json:"data"`
}

// PollSpotPrice polls the quote API at the given interval.
// getCredentials is called before each request so fresh token/cookie are always used.
// onUnauthorized is called on 401 — it should refresh the credentials and return nil on success.
// After a successful refresh the request is retried once before sleeping.
func PollSpotPrice(getCredentials func() (string, string), onUnauthorized func() error, symbol string, interval time.Duration) chan float64 {
	ch := make(chan float64, 1)

	go func() {
		defer close(ch)

		client := &http.Client{Timeout: 15 * time.Second}
		url := fmt.Sprintf("https://www.barchart.com/proxies/core-api/v1/quotes/get?symbol=%s&fields=lastPrice&raw=1", symbol)
		backoff := 3 * time.Second

		doRequest := func() (float64, int, time.Duration) {
			token, cookie := getCredentials()
			req, err := http.NewRequest("GET", url, nil)
			if err != nil {
				log.Printf("[spot-poller] failed to create request: %v", err)
				return 0, 0, 0
			}
			req.Header.Set("accept", "application/json")
			req.Header.Set("cookie", cookie)
			req.Header.Set("referer", fmt.Sprintf("https://www.barchart.com/futures/quotes/%s/overview", symbol))
			req.Header.Set("user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36")
			req.Header.Set("x-xsrf-token", token)

			resp, err := client.Do(req)
			if err != nil {
				log.Printf("[spot-poller] request failed: %v", err)
				return 0, 0, 0
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				retryAfter := time.Duration(0)
				if resp.StatusCode == http.StatusTooManyRequests {
					if raw := resp.Header.Get("Retry-After"); raw != "" {
						if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
							retryAfter = time.Duration(secs) * time.Second
						}
					}
				}
				return 0, resp.StatusCode, retryAfter
			}

			var result spotResult
			if err := json.Unmarshal(body, &result); err == nil && len(result.Data) > 0 {
				return result.Data[0].Raw.LastPrice, http.StatusOK, 0
			}
			return 0, http.StatusOK, 0
		}

		for {
			price, status, retryAfter := doRequest()

			if status == http.StatusUnauthorized {
				log.Println("[spot-poller] 401 — refreshing credentials")
				if onUnauthorized != nil {
					if err := onUnauthorized(); err != nil {
						log.Printf("[spot-poller] credential refresh failed: %v", err)
					} else {
						log.Println("[spot-poller] credentials refreshed — retrying")
						price, status, retryAfter = doRequest()
					}
				}
			}

			if status == http.StatusOK && price > 0 {
				ch <- price
				return
			}

			if status == http.StatusTooManyRequests {
				wait := retryAfter
				if wait <= 0 {
					wait = backoff
				}
				log.Printf("[spot-poller] rate limited (429) for %s — backing off %s", symbol, wait)
				time.Sleep(wait)
				if backoff < 30*time.Second {
					backoff *= 2
					if backoff > 30*time.Second {
						backoff = 30 * time.Second
					}
				}
				continue
			}

			if status != http.StatusOK && status != 0 {
				log.Printf("[spot-poller] unexpected status %d", status)
			}

			time.Sleep(interval)
		}
	}()

	return ch
}

// GetSpotPriceOnce fetches the spot price once (no Playwright).
func GetSpotPriceOnce() float64 {
	token := os.Getenv("TOKEN")
	cookie := os.Getenv("COOKIE")

	if token == "" || cookie == "" {
		log.Fatal("TOKEN or COOKIE env vars not set")
	}

	client := &http.Client{Timeout: 10 * time.Second}
	url := "https://www.barchart.com/proxies/core-api/v1/quotes/get?symbol=ES*0&fields=lastPrice&raw=1"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("failed to create request: %v", err)
		return 0
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("cookie", cookie)
	req.Header.Set("referer", "https://www.barchart.com/futures/quotes/ESM26/overview")
	req.Header.Set("user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36")
	req.Header.Set("x-xsrf-token", token)

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("request failed: %v", err)
		return 0
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("unexpected status %s: %s", resp.Status, string(body))
		return 0
	}

	var result spotResult
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatalf("json unmarshal failed: %v", err)
		return 0
	}

	if len(result.Data) == 0 {
		log.Fatal("no data in spot price response")
		return 0
	}

	price := result.Data[0].Raw.LastPrice
	fmt.Printf("✅ Spot price: %.2f\n", price)
	return price
}
