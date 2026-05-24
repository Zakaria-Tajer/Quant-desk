package middleware

import (
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"zakaria-tajer/rulex-market-analytics/utils"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	mu           sync.RWMutex
	refreshMu    sync.Mutex
	isRefreshing bool
	lastRefresh  time.Time
	Token        string
	Cookie       string
}

func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{
		Token:  os.Getenv("TOKEN"),
		Cookie: os.Getenv("COOKIE"),
	}
}

// Refresh is the public entry point for triggering a credential refresh.
func (a *AuthMiddleware) Refresh() error { return a.refresh() }

func (a *AuthMiddleware) refresh() error {
	// prevent multiple simultaneous refreshes
	a.refreshMu.Lock()
	if a.isRefreshing {
		a.refreshMu.Unlock()
		return nil
	}
	a.isRefreshing = true
	a.refreshMu.Unlock()

	defer func() {
		a.refreshMu.Lock()
		a.isRefreshing = false
		a.refreshMu.Unlock()
	}()

	log.Println("🔄 Refreshing Barchart credentials...")
	if err := utils.GetCookie(); err != nil {
		return err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.Token = os.Getenv("TOKEN")
	a.Cookie = os.Getenv("COOKIE")
	a.lastRefresh = time.Now()
	log.Println("✅ Credentials refreshed successfully")
	return nil
}

func (a *AuthMiddleware) GetCredentials() (string, string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.Token, a.Cookie
}

func (a *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// check status after handler runs
		if c.Writer.Status() == http.StatusBadGateway {
			go func() {
				if err := a.refresh(); err != nil {
					log.Printf("❌ Credential refresh failed: %v", err)
				}
			}()

			// override response with retry message
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "session expired, refreshing credentials — retry in 15 seconds",
				"retryIn": 15,
			})
		}
	}
}
