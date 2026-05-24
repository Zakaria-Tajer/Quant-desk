package gex

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"zakaria-tajer/rulex-market-analytics/internal/options"
	"zakaria-tajer/rulex-market-analytics/internal/options/types"
)

type Calculator struct{}

func NewCalculator() *Calculator {
	return &Calculator{}
}

var (
	ErrNoQuotes     = fmt.Errorf("no quotes provided")
	ErrNoFrontMonth = fmt.Errorf("no front-month options found")
)

type calcData struct {
	filtered          []options.OptionQuote
	strikes           []float64
	gexByStrike       map[float64]float64
	dexByStrike       map[float64]float64
	oiByStrike        map[float64]int64
	charmByStrike     map[float64]float64
	vannaByStrike     map[float64]float64
	totalCallOI       int64
	totalPutOI        int64
	callVolume        int64
	putVolume         int64
	totalVolume       int64
	totalGEX          float64
	callGEX           float64
	putGEX            float64
	totalCharm        float64
	totalVanna        float64
	totalDEX          float64
	callDEX           float64
	putDEX            float64
	putCallRatio      float64
	volumePCRatio     float64
	zeroGamma         float64
	Multiplier        float64
	positiveLevels    []options.GEXLevel
	negativeLevels    []options.GEXLevel
	positiveDEXLevels []options.DEXLevel
	negativeDEXLevels []options.DEXLevel
	allGEXLevels      []options.GEXLevel
	allDEXLevels      []options.DEXLevel
	topCharmStrikes   []options.GreekLevel
	topVannaStrikes   []options.GreekLevel
}

func (c *Calculator) computeBase(quotes []options.OptionQuote, expiryTime time.Time, margin options.MarginRequirement, spotPrice float64) (*calcData, error) {
	if len(quotes) == 0 {
		return nil, ErrNoQuotes
	}

	filtered := filterByExpiry(quotes, expiryTime)
	if len(filtered) == 0 {
		return nil, fmt.Errorf("no quotes after expiry filter for %v", expiryTime)
	}

	gexByStrike   := make(map[float64]float64)
	dexByStrike   := make(map[float64]float64)
	oiByStrike    := make(map[float64]int64)
	charmByStrike := make(map[float64]float64)
	vannaByStrike := make(map[float64]float64)
	var totalCallOI, totalPutOI int64
	var callVolume, putVolume int64
	var totalVolume int64

	multiplier := margin.Multiplier

	var callGEX, putGEX, callDEX, putDEX float64
	var totalCharm, totalVanna float64

	tYears := math.Max(0, expiryTime.Sub(time.Now()).Hours()/(24*365))

	for _, q := range filtered {
		gex := float64(q.OpenInterest) * q.Gamma * multiplier
		if q.Type == "C" {
			gexByStrike[q.Strike] += gex
			callGEX += gex
		} else if q.Type == "P" {
			gexByStrike[q.Strike] -= gex
			putGEX -= gex
		}

		dex := float64(q.OpenInterest) * q.Delta * multiplier
		dexByStrike[q.Strike] += dex
		if q.Type == "C" {
			totalCallOI += q.OpenInterest
			callDEX += dex
			callVolume += q.Volume
		} else if q.Type == "P" {
			totalPutOI += q.OpenInterest
			putDEX += dex
			putVolume += q.Volume
		}

		iv := q.ImpliedVol / 100.0
		sign := 1.0
		if q.Type == "P" {
			sign = -1.0
		}
		oi := float64(q.OpenInterest)
		rawCharm := sign * oi * charmPerOption(q.Strike, spotPrice, iv, tYears) * multiplier
		rawVanna := sign * oi * vannaPerOption(q.Strike, spotPrice, iv, tYears) * multiplier
		totalCharm += rawCharm
		totalVanna += rawVanna
		charmByStrike[q.Strike] += rawCharm
		vannaByStrike[q.Strike] += rawVanna

		oiByStrike[q.Strike] += q.OpenInterest
		totalVolume += q.Volume
	}

	strikes := make([]float64, 0, len(gexByStrike))
	for strike := range gexByStrike {
		strikes = append(strikes, strike)
	}
	sort.Float64s(strikes)

	zeroGamma := findZeroGamma(strikes, gexByStrike, spotPrice)
	positiveLevels, negativeLevels := extractTopLevels(strikes, gexByStrike, 3)
	positiveDEXLevels, negativeDEXLevels := extractDEXLevels(strikes, dexByStrike, 3)

	allPositiveLevels, allNegativeLevels := extractTopLevels(strikes, gexByStrike, len(strikes))
	allPositiveDEXLevels, allNegativeDEXLevels := extractDEXLevels(strikes, dexByStrike, len(strikes))
	totalGEX := 0.0
	for _, g := range gexByStrike {
		totalGEX += g
	}

	totalDEX := 0.0
	for _, d := range dexByStrike {
		totalDEX += d
	}

	var putCallRatio float64
	if totalCallOI > 0 {
		putCallRatio = float64(totalPutOI) / float64(totalCallOI)
	}

	var volumePCRatio float64
	if callVolume > 0 {
		volumePCRatio = float64(putVolume) / float64(callVolume)
	}

	return &calcData{
		filtered:          filtered,
		strikes:           strikes,
		gexByStrike:       gexByStrike,
		dexByStrike:       dexByStrike,
		oiByStrike:        oiByStrike,
		charmByStrike:     charmByStrike,
		vannaByStrike:     vannaByStrike,
		totalCallOI:       totalCallOI,
		totalPutOI:        totalPutOI,
		callVolume:        callVolume,
		putVolume:         putVolume,
		totalVolume:       totalVolume,
		totalGEX:          totalGEX,
		callGEX:           callGEX,
		putGEX:            putGEX,
		totalCharm:        totalCharm / 365,
		totalVanna:        totalVanna / 100,
		totalDEX:          totalDEX,
		callDEX:           callDEX,
		putDEX:            putDEX,
		putCallRatio:      putCallRatio,
		volumePCRatio:     volumePCRatio,
		zeroGamma:         zeroGamma,
		Multiplier:        multiplier,
		positiveLevels:    positiveLevels,
		negativeLevels:    negativeLevels,
		positiveDEXLevels: positiveDEXLevels,
		negativeDEXLevels: negativeDEXLevels,
		allGEXLevels:      append(allPositiveLevels, allNegativeLevels...),
		allDEXLevels:      append(allPositiveDEXLevels, allNegativeDEXLevels...),
		topCharmStrikes:   extractTopGreekStrikes(strikes, charmByStrike, spotPrice, 365, 3, "charm"),
		topVannaStrikes:   extractTopGreekStrikes(strikes, vannaByStrike, spotPrice, 100, 3, "vanna"),
	}, nil

}

func (c *Calculator) NewCalculator(ctx context.Context, quotes []options.OptionQuote, mQuotes []options.OptionQuote, spotPrice float64, prevClose float64, margin options.MarginRequirement, frontMonthOnly bool, isOpen bool, expiryTime time.Time) (*types.GEXResult, error) {

	d, err := c.computeBase(quotes, expiryTime, margin, spotPrice)
	if err != nil {
		return nil, err
	}

	rthRI, overnightRI, iv := computeRiskInterval(d.filtered, spotPrice)
	mhp := computeMHPFromQuotes(mQuotes, spotPrice, d.Multiplier)
	whp := computeWHPFromQuotes(d.filtered, spotPrice, d.Multiplier)
	oiClusters, maxCluster := computeOIClusters(d.strikes, d.oiByStrike, spotPrice, d.totalCallOI+d.totalPutOI, d.gexByStrike, d.dexByStrike, 7)

	ddBands := computeDDBands(prevClose, rthRI, overnightRI, iv)

	zeroGammaCtx := computeZeroGammaContext(d.zeroGamma, spotPrice, d.totalGEX)
	ddCtx := computeDDContext(spotPrice, ddBands)

	result := &types.GEXResult{

		Market: types.Market{
			Symbol:    d.filtered[0].Symbol,
			SpotPrice: spotPrice,
			Expiry:    d.filtered[0].Expiry,
			Date:      time.Now(),
		},
		Gamma: types.Gamma{
			TotalGEX:        d.totalGEX,
			CallGEX:         d.callGEX,
			PutGEX:          d.putGEX,
			CharmExposure:   d.totalCharm,
			VannaExposure:   d.totalVanna,
			ZeroGamma:       d.zeroGamma,
			ZeroGammaCtx:    zeroGammaCtx,
			PositiveLevels:  d.positiveLevels,
			NegativeLevels:  d.negativeLevels,
			AllLevels:       d.allGEXLevels,
			MHP:             mhp,
			WHP:             whp,
			TopCharmStrikes: d.topCharmStrikes,
			TopVannaStrikes: d.topVannaStrikes,
		},
		Delta: types.Delta{
			TotalDEX:          d.totalDEX,
			CallDEX:           d.callDEX,
			PutDEX:            d.putDEX,
			PositiveDEXLevels: d.positiveDEXLevels,
			NegativeDEXLevels: d.negativeDEXLevels,
			AllDEXLevels:      d.allDEXLevels,
		},
		Positioning: types.Positioning{
			OIClusters:        oiClusters,
			MaxCluster:        maxCluster,
			TotalVolume:       d.totalVolume,
			TotalOpenInterest: d.totalCallOI + d.totalPutOI,
			PutCallRatio:      d.putCallRatio,
			CallVolume:        d.callVolume,
			PutVolume:         d.putVolume,
			VolumePCRatio:     d.volumePCRatio,
		},
		Risk: types.Risk{
			DDBands:   ddBands,
			DDContext: ddCtx,
		},
		ExpiryContext: computeExpiryContext(d.filtered[0].Expiry),
		UpdatedAt:     time.Now(),
	}

	return result, nil
}

func (c *Calculator) MonthlyCalculator(ctx context.Context, quotes []options.OptionQuote, spotPrice float64, prevClose float64, margin options.MarginRequirement, frontMonthOnly bool, isOpen bool, expiryTime time.Time) (*types.GEXResult, error) {

	d, err := c.computeBase(quotes, expiryTime, margin, spotPrice)
	if err != nil {
		return nil, err
	}
	mhp := computeMHPFromQuotes(d.filtered, spotPrice, d.Multiplier)
	oiClusters, maxCluster := computeOIClusters(d.strikes, d.oiByStrike, spotPrice, d.totalCallOI+d.totalPutOI, d.gexByStrike, d.dexByStrike, 7)

	zeroGammaCtx := computeZeroGammaContext(d.zeroGamma, spotPrice, d.totalGEX)

	result := &types.GEXResult{

		Market: types.Market{
			Symbol:    d.filtered[0].Symbol,
			SpotPrice: spotPrice,
			Expiry:    d.filtered[0].Expiry,
			Date:      time.Now(),
		},
		Gamma: types.Gamma{
			TotalGEX:       d.totalGEX,
			CallGEX:        d.callGEX,
			PutGEX:         d.putGEX,
			CharmExposure:  d.totalCharm,
			VannaExposure:  d.totalVanna,
			ZeroGamma:      d.zeroGamma,
			ZeroGammaCtx:   zeroGammaCtx,
			PositiveLevels: d.positiveLevels,
			NegativeLevels: d.negativeLevels,
			AllLevels:      d.allGEXLevels,
			MHP:            mhp,
		},
		Delta: types.Delta{
			TotalDEX:          d.totalDEX,
			CallDEX:           d.callDEX,
			PutDEX:            d.putDEX,
			PositiveDEXLevels: d.positiveDEXLevels,
			NegativeDEXLevels: d.negativeDEXLevels,
			AllDEXLevels:      d.allDEXLevels,
		},
		Positioning: types.Positioning{
			OIClusters:        oiClusters,
			MaxCluster:        maxCluster,
			TotalVolume:       d.totalVolume,
			TotalOpenInterest: d.totalCallOI + d.totalPutOI,
			PutCallRatio:      d.putCallRatio,
		},

		UpdatedAt: time.Now(),
	}

	return result, nil
}

func computeMHPFromQuotes(quotes []options.OptionQuote, spotPrice float64, multiplier float64) options.MHPLevel {
	if len(quotes) == 0 {
		return options.MHPLevel{}
	}

	gexByStrike := make(map[float64]float64)
	dexByStrike := make(map[float64]float64)

	for _, q := range quotes {
		gex := float64(q.OpenInterest) * q.Gamma * multiplier
		if q.Type == "C" {
			gexByStrike[q.Strike] += gex
		} else {
			gexByStrike[q.Strike] -= gex
		}
		dexByStrike[q.Strike] += float64(q.OpenInterest) * q.Delta * multiplier
	}

	strikes := make([]float64, 0, len(gexByStrike))
	for s := range gexByStrike {
		strikes = append(strikes, s)
	}

	return computeMHP(strikes, gexByStrike, dexByStrike, spotPrice)
}

// computeWHPFromQuotes finds the weekly hedge pressure level using proximity-weighted scoring.
// Unlike MHP (which picks the raw largest GEX), WHP scores each strike as |GEX| / (distance_to_spot + 1)
// so that near-money strikes with acute hedging obligation beat far strikes with bigger but less relevant gamma.
func computeWHPFromQuotes(quotes []options.OptionQuote, spotPrice float64, multiplier float64) options.MHPLevel {
	if len(quotes) == 0 {
		return options.MHPLevel{}
	}

	gexByStrike := make(map[float64]float64)
	dexByStrike := make(map[float64]float64)

	for _, q := range quotes {
		gex := float64(q.OpenInterest) * q.Gamma * multiplier
		if q.Type == "C" {
			gexByStrike[q.Strike] += gex
		} else {
			gexByStrike[q.Strike] -= gex
		}
		dexByStrike[q.Strike] += float64(q.OpenInterest) * q.Delta * multiplier
	}

	strikes := make([]float64, 0, len(gexByStrike))
	for s := range gexByStrike {
		strikes = append(strikes, s)
	}

	var whpStrike float64
	var bestScore float64

	for _, strike := range strikes {
		dist := math.Abs(strike - spotPrice)
		score := math.Abs(gexByStrike[strike]) / (dist + 1)
		if score > bestScore {
			bestScore = score
			whpStrike = strike
		}
	}

	whpGEX := gexByStrike[whpStrike]

	var whpType, behavior string
	if whpGEX > 0 {
		whpType = "positive_gamma"
		behavior = "mean_reversion"
	} else {
		whpType = "negative_gamma"
		behavior = "volatility_expansion"
	}

	return options.MHPLevel{
		Strike:        options.Strike(whpStrike),
		GEX:           whpGEX,
		DEX:           dexByStrike[whpStrike],
		Type:          whpType,
		ExpectedBehavior: behavior,
		DistToSpot:    whpStrike - spotPrice,
		IsAboveSpot:   whpStrike > spotPrice,
	}
}

func nearMoneyFilterPct(quotes []options.OptionQuote, spot, pct float64) []options.OptionQuote {
	upper := spot * (1 + pct)
	lower := spot * (1 - pct)

	filtered := make([]options.OptionQuote, 0, len(quotes))
	for _, q := range quotes {
		if q.Strike >= lower && q.Strike <= upper {
			filtered = append(filtered, q)
		}
	}
	return filtered
}
func computeMHP(strikes []float64, gexByStrike map[float64]float64, dexByStrike map[float64]float64, spotPrice float64) options.MHPLevel {

	var bullishStrike, bearishStrike float64
	var bullishGEX, bearishGEX float64

	for _, strike := range strikes {
		gex := gexByStrike[strike]

		if gex > bullishGEX {
			bullishGEX = gex
			bullishStrike = strike
		}

		if gex < bearishGEX {
			bearishGEX = gex
			bearishStrike = strike
		}
	}

	// dominant force = whichever has larger absolute magnitude
	mhpStrike := bullishStrike
	mhpGEX := bullishGEX

	if math.Abs(bearishGEX) > math.Abs(bullishGEX) {
		mhpStrike = bearishStrike
		mhpGEX = bearishGEX
	}

	var mhpType string
	var behavior string

	if mhpGEX > 0 {
		mhpType = "positive_gamma"
		behavior = "mean_reversion"
	} else {
		mhpType = "negative_gamma"
		behavior = "volatility_expansion"
	}

	return options.MHPLevel{
		Strike:           options.Strike(mhpStrike),
		GEX:              mhpGEX,
		DEX:              dexByStrike[mhpStrike],
		Type:             mhpType,
		ExpectedBehavior: behavior,

		DistToSpot:    mhpStrike - spotPrice,
		IsAboveSpot:   mhpStrike > spotPrice,
		BullishStrike: options.Strike(bullishStrike),
		BullishGEX:    bullishGEX,
		BearishStrike: options.Strike(bearishStrike),
		BearishGEX:    bearishGEX,
	}
}

func extractTopGreekStrikes(strikes []float64, byStrike map[float64]float64, spot, divisor float64, n int, label string) []options.GreekLevel {
	type rec struct {
		strike float64
		val    float64
	}
	recs := make([]rec, 0, len(strikes))
	for _, s := range strikes {
		if v := byStrike[s]; v != 0 {
			recs = append(recs, rec{s, v / divisor})
		}
	}
	sort.Slice(recs, func(i, j int) bool {
		return math.Abs(recs[i].val) > math.Abs(recs[j].val)
	})
	if n > len(recs) {
		n = len(recs)
	}
	out := make([]options.GreekLevel, n)
	for i := 0; i < n; i++ {
		out[i] = options.GreekLevel{
			Strike:      options.Strike(recs[i].strike),
			Value:       recs[i].val,
			AbsValue:    math.Abs(recs[i].val),
			Label:       label,
			IsAboveSpot: recs[i].strike > spot,
			DistToSpot:  recs[i].strike - spot,
		}
	}
	return out
}

func computeRiskInterval(quotes []options.OptionQuote, spotPrice float64) (rthRI, overnightRI, atmIV float64) {
	minDist := math.MaxFloat64
	for _, q := range quotes {
		if q.ImpliedVol <= 0 {
			continue
		}
		dist := math.Abs(q.Strike - spotPrice)
		if dist < minDist {
			minDist = dist
			atmIV = q.ImpliedVol / 100.0
		}
	}

	if atmIV == 0 {
		return 0, 0, 0
	}

	rthRI = spotPrice * atmIV * math.Sqrt(6.5/(252.0*24.0))
	overnightRI = spotPrice * atmIV * math.Sqrt(16.5/(252.0*24.0))
	return rthRI, overnightRI, atmIV
}

func computeDDBands(prevClose, rthRI, overnightRI, atmIV float64) []options.DDBand {
	if prevClose == 0 || rthRI == 0 {
		return nil
	}
	return []options.DDBand{
		{
			Upper:          prevClose + rthRI,
			Lower:          prevClose - rthRI,
			RiskInterval:   rthRI,
			PrevClose:      prevClose,
			ATMIV:          atmIV * 100,
			OvernightHours: 6.5,
			Label:          "RTH",
		},
		{
			Upper:          prevClose + overnightRI,
			Lower:          prevClose - overnightRI,
			RiskInterval:   overnightRI,
			PrevClose:      prevClose,
			ATMIV:          atmIV * 100,
			OvernightHours: 16.5,
			Label:          "Overnight",
		},
	}
}

func computeExpiryContext(expiry time.Time) types.ExpiryContext {
	now := time.Now().UTC()
	expiry = expiry.UTC()

	hoursLeft := expiry.Sub(now).Hours()
	if hoursLeft < 0 {
		hoursLeft = 0
	}
	dte := int(math.Ceil(hoursLeft / 24))

	var charmRisk string
	switch {
	case dte <= 3:
		charmRisk = "HIGH"
	case dte <= 7:
		charmRisk = "MEDIUM"
	default:
		charmRisk = "LOW"
	}

	var vannaRisk string
	switch {
	case dte <= 5:
		vannaRisk = "HIGH"
	case dte <= 10:
		vannaRisk = "MEDIUM"
	default:
		vannaRisk = "LOW"
	}

	var regime string
	switch {
	case dte <= 2:
		regime = "PINNING"
	case dte <= 7:
		regime = "DECAY"
	default:
		regime = "NORMAL"
	}

	return types.ExpiryContext{
		DaysToExpiry:  dte,
		HoursToExpiry: math.Round(hoursLeft*10) / 10,
		CharmRisk:     charmRisk,
		VannaRisk:     vannaRisk,
		ExpiryRegime:  regime,
	}
}

func findFrontMonthExpiry(quotes []options.OptionQuote) time.Time {
	var earliest time.Time
	for _, q := range quotes {
		if q.Expiry.IsZero() {
			continue
		}
		if earliest.IsZero() || q.Expiry.Before(earliest) {
			earliest = q.Expiry
		}
	}
	return earliest
}

func filterByExpiry(quotes []options.OptionQuote, expiry time.Time) []options.OptionQuote {
	expiry = expiry.UTC().Truncate(24 * time.Hour)

	var filtered []options.OptionQuote
	for _, q := range quotes {
		if q.Expiry.UTC().Truncate(24 * time.Hour).Equal(expiry) {
			filtered = append(filtered, q)
		}
	}
	return filtered
}
func findZeroGamma(
	strikes []float64,
	gexByStrike map[float64]float64,
	currentPrice float64,
) float64 {
	if len(strikes) == 0 {
		return 0
	}

	sort.Float64s(strikes) // fix #1

	var crossings []float64
	var prevStrike, prevGEX float64

	for i, strike := range strikes {
		gex := gexByStrike[strike]
		if gex == 0 {
			crossings = append(crossings, strike)
		}
		if i > 0 {
			if (prevGEX > 0 && gex < 0) || (prevGEX < 0 && gex > 0) {
				gap := prevGEX - gex
				if gap != 0 { // fix #2
					ratio := prevGEX / gap
					crossings = append(crossings, prevStrike+ratio*(strike-prevStrike))
				}
			}
		}
		prevStrike = strike
		prevGEX = gex
	}

	if len(crossings) == 0 {
		// fallback: closest to zero GEX
		closest := strikes[0]
		minAbs := math.Abs(gexByStrike[closest])
		for _, s := range strikes[1:] {
			if a := math.Abs(gexByStrike[s]); a < minAbs {
				minAbs = a
				closest = s
			}
		}
		return closest
	}

	// fix #3 + #4: return crossing closest to current price
	best := crossings[0]
	for _, c := range crossings[1:] {
		if math.Abs(c-currentPrice) < math.Abs(best-currentPrice) {
			best = c
		}
	}
	return best
}

func extractTopLevels(strikes []float64, gexByStrike map[float64]float64, n int) ([]options.GEXLevel, []options.GEXLevel) {
	type level struct {
		strike float64
		gex    float64
	}
	var positives, negatives []level

	for _, strike := range strikes {
		gex := gexByStrike[strike]
		if gex > 0 {
			positives = append(positives, level{strike, gex})
		} else if gex < 0 {
			negatives = append(negatives, level{strike, gex})
		}
	}

	// Sort descending by absolute GEX magnitude
	sort.Slice(positives, func(i, j int) bool {
		return positives[i].gex > positives[j].gex
	})
	sort.Slice(negatives, func(i, j int) bool {
		return negatives[i].gex < negatives[j].gex // more negative first
	})

	// Take top N
	pos := make([]options.GEXLevel, 0, n)
	for i := 0; i < n && i < len(positives); i++ {
		pos = append(pos, options.GEXLevel{
			Strike: options.Strike(positives[i].strike),
			GEX:    positives[i].gex,
			Label:  "GEX+",
		})
	}

	neg := make([]options.GEXLevel, 0, n)
	for i := 0; i < n && i < len(negatives); i++ {
		neg = append(neg, options.GEXLevel{
			Strike: options.Strike(negatives[i].strike),
			GEX:    negatives[i].gex,
			Label:  "GEX-",
		})
	}

	return pos, neg
}

func extractDEXLevels(strikes []float64, dexByStrike map[float64]float64, n int) ([]options.DEXLevel, []options.DEXLevel) {
	type level struct {
		strike float64
		dex    float64
	}
	var positives, negatives []level

	for _, strike := range strikes {
		dex := dexByStrike[strike]
		if dex > 0 {
			positives = append(positives, level{strike, dex})
		} else if dex < 0 {
			negatives = append(negatives, level{strike, dex})
		}
	}

	// Sort descending by absolute DEX magnitude
	sort.Slice(positives, func(i, j int) bool {
		return positives[i].dex > positives[j].dex
	})
	sort.Slice(negatives, func(i, j int) bool {
		return negatives[i].dex < negatives[j].dex // more negative first
	})

	// Take top N
	pos := make([]options.DEXLevel, 0, n)
	for i := 0; i < n && i < len(positives); i++ {
		pos = append(pos, options.DEXLevel{
			Strike: options.Strike(positives[i].strike),
			DEX:    positives[i].dex,
			Label:  "DEX+",
		})
	}

	neg := make([]options.DEXLevel, 0, n)
	for i := 0; i < n && i < len(negatives); i++ {
		neg = append(neg, options.DEXLevel{
			Strike: options.Strike(negatives[i].strike),
			DEX:    negatives[i].dex,
			Label:  "DEX-",
		})
	}

	return pos, neg
}

func extractOIClusters(strikes []float64, oiByStrike map[float64]int64, spotPrice float64, n int) []options.OILevel {
	if len(strikes) == 0 {
		return nil
	}

	type oiRec struct {
		strike float64
		oi     int64
	}

	// build sorted slice by OI descending
	recs := make([]oiRec, 0, len(strikes))
	for _, strike := range strikes {
		recs = append(recs, oiRec{strike, oiByStrike[strike]})
	}
	sort.Slice(recs, func(i, j int) bool {
		return recs[i].oi > recs[j].oi
	})

	// take top N by raw OI — these are the strikes that actually matter
	if len(recs) < n {
		n = len(recs)
	}

	clusters := make([]options.OILevel, n)
	for i := 0; i < n; i++ {
		clusters[i] = options.OILevel{
			Strike:  options.Strike(recs[i].strike),
			TotalOI: recs[i].oi,
		}
	}

	return clusters
}

func findEarliestExpiry(quotes []options.OptionQuote) time.Time {
	var earliest time.Time
	for _, q := range quotes {
		if q.Expiry.IsZero() {
			continue
		}
		if earliest.IsZero() || q.Expiry.Before(earliest) {
			earliest = q.Expiry
		}
	}
	return earliest
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func normalPDF(x float64) float64 {
	return math.Exp(-0.5*x*x) / math.Sqrt(2*math.Pi)
}

// charmPerOption returns the rate of delta change per year due to time decay (r=0 futures approximation).
// Caller divides by 365 to convert to per-calendar-day before aggregating.
func charmPerOption(strike, spot, iv, tYears float64) float64 {
	if tYears <= 0 || iv <= 0 || spot <= 0 || strike <= 0 {
		return 0
	}
	sqrtT := math.Sqrt(tYears)
	d1 := (math.Log(spot/strike) + 0.5*iv*iv*tYears) / (iv * sqrtT)
	d2 := d1 - iv*sqrtT
	return normalPDF(d1) * d2 / (2 * tYears)
}

// vannaPerOption returns the rate of delta change per unit of implied vol (r=0 futures approximation).
// Caller divides by 100 to convert to per-1%-IV-move before aggregating.
func vannaPerOption(strike, spot, iv, tYears float64) float64 {
	if tYears <= 0 || iv <= 0 || spot <= 0 || strike <= 0 {
		return 0
	}
	sqrtT := math.Sqrt(tYears)
	d1 := (math.Log(spot/strike) + 0.5*iv*iv*tYears) / (iv * sqrtT)
	d2 := d1 - iv*sqrtT
	return -normalPDF(d1) * d2 / iv
}
