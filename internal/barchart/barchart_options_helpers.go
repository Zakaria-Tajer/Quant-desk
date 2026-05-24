package barchart

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"zakaria-tajer/rulex-market-analytics/internal/options"
	"zakaria-tajer/rulex-market-analytics/internal/options/types"
)

func MapToOptionQuotes(symbol string, expiry time.Time, resp *types.CombinedApiResponse) []options.OptionQuote {
	total := len(resp.Data.Call) + len(resp.Data.Put)
	quotes := make([]options.OptionQuote, 0, total)

	log.Println("Expiry mqp to optionquotes", expiry)
	for _, c := range resp.Data.Call {
		quotes = append(quotes, mapEntry(symbol, expiry, c, "C"))
	}
	for _, p := range resp.Data.Put {
		quotes = append(quotes, mapEntry(symbol, expiry, p, "P"))
	}

	return quotes
}

// mapEntry maps a single CombinedOptionEntry to an OptionQuote
func mapEntry(symbol string, expiry time.Time, e types.CombinedOptionEntry, optType string) options.OptionQuote {
	return options.OptionQuote{
		Symbol:       symbol,
		Strike:       e.StrikePrice,
		Expiry:       expiry,
		Type:         optType,
		Bid:          e.BidPrice,
		Ask:          e.AskPrice,
		Last:         e.LastPrice,
		Volume:       derefInt64(e.Volume),
		OpenInterest: derefInt64(e.OpenInterest),
		ImpliedVol:   e.OptImpliedVolatility,
		Delta:        e.Delta,
		Gamma:        e.Gamma,
		Theta:        e.Theta,
		Vega:         e.Vega,
		Rho:          0,
	}
}

func derefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}
func NearMoneyFilter(quotes []options.OptionQuote, spotPrice float64, pct float64) []options.OptionQuote {
	if spotPrice <= 0 || pct <= 0 {
		return quotes
	}

	lower := spotPrice * (1 - pct)
	upper := spotPrice * (1 + pct)

	filtered := make([]options.OptionQuote, 0, len(quotes))
	for _, q := range quotes {
		if q.Strike >= lower && q.Strike <= upper {
			filtered = append(filtered, q)
		}
	}
	return filtered
}

// GammaThresholdFilter removes quotes with near-zero gamma
// that would corrupt GEX calculations (e.g. scientific notation values like 2.28e-126)
// threshold = 0.0001 is a safe default for ES
func GammaThresholdFilter(quotes []options.OptionQuote, threshold float64) []options.OptionQuote {
	filtered := make([]options.OptionQuote, 0, len(quotes))
	for _, q := range quotes {
		if q.Gamma >= threshold || q.Gamma <= -threshold {
			filtered = append(filtered, q)
		}
	}
	return filtered
}

func ParseExpiryFromSymbol(contract string) (time.Time, error) {
	monthCodes := map[byte]time.Month{
		'F': time.January, 'G': time.February, 'H': time.March,
		'J': time.April, 'K': time.May, 'M': time.June,
		'N': time.July, 'Q': time.August, 'U': time.September,
		'V': time.October, 'X': time.November, 'Z': time.December,
	}

	if len(contract) < 4 {
		return time.Time{}, fmt.Errorf("invalid contract symbol: %s", contract)
	}

	var monthCode byte
	var weekNum int
	var yearStr string

	if wIndex := strings.IndexByte(contract, 'W'); wIndex != -1 {
		// Weekly format: MW4J26 → 'W' + week='4' + month='J' + year="26"
		if wIndex+3 >= len(contract) {
			return time.Time{}, fmt.Errorf("invalid weekly contract symbol: %s", contract)
		}

		weekChar := contract[wIndex+1]
		monthCode = contract[wIndex+2]
		yearStr = contract[wIndex+3:]

		var err error
		weekNum, err = strconv.Atoi(string(weekChar))
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid week number: %c", weekChar)
		}
	} else {
		// Monthly format: GCZ26 → month='Z', year="26"
		monthCode = contract[len(contract)-3]
		yearStr = contract[len(contract)-2:]
		weekNum = 0 // No week indicator for monthly
	}

	month, ok := monthCodes[monthCode]
	if !ok {
		return time.Time{}, fmt.Errorf("unknown month code: %c", monthCode)
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid year: %s", yearStr)
	}
	year += 2000

	if weekNum > 0 {
		// Weekly expiry
		return nthFriday(year, month, weekNum), nil
	} else {
		// Monthly expiry: third Friday of the month
		return nthFriday(year, month, 3), nil
	}
}

func nthFriday(year int, month time.Month, n int) time.Time {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)

	daysUntilFriday := (time.Friday - first.Weekday() + 7) % 7
	firstFriday := first.AddDate(0, 0, int(daysUntilFriday))

	return firstFriday.AddDate(0, 0, (n-1)*7)
}
