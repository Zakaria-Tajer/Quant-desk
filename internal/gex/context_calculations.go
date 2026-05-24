package gex

import (
	"math"
	"sort"
	"zakaria-tajer/rulex-market-analytics/internal/options"
	"zakaria-tajer/rulex-market-analytics/internal/options/types"
)

// C) Zero Gamma Context
func computeZeroGammaContext(zeroGamma float64, spotPrice float64, totalGEX float64) types.ZeroGammaContext {
	dist := spotPrice - zeroGamma
	isAbove := zeroGamma > spotPrice

	pct := dist / spotPrice * 100

	regime := "LONG_GAMMA"
	if totalGEX < 0 {
		regime = "SHORT_GAMMA"
	}

	return types.ZeroGammaContext{
		Strike:           options.Strike(zeroGamma),
		DistanceFromSpot: dist,
		DistancePct:      math.Round(pct*1000) / 10,
		IsAboveSpot:      isAbove,
		Regime:           regime,
	}
}

// D) DD Context
func computeDDContext(spotPrice float64, ddBands []options.DDBand) types.DDContext {
	if len(ddBands) == 0 {
		return types.DDContext{}
	}

	band := ddBands[0]
	insideBand := spotPrice >= band.Lower && spotPrice <= band.Upper
	distToUpper := band.Upper - spotPrice
	distToLower := spotPrice - band.Lower

	riskState := "COMPRESSION"
	if !insideBand {
		riskState = "EXPANSION"
	}

	return types.DDContext{
		InsideBand:      insideBand,
		DistanceToUpper: distToUpper,
		DistanceToLower: distToLower,
		RiskState:       riskState,
	}
}

// E) OI Clusters with normalization and confluence
func computeOIClusters(strikes []float64, oiByStrike map[float64]int64, spotPrice float64, totalOI int64, gexStrikes map[float64]float64, dexStrikes map[float64]float64, n int) ([]types.OICluster, types.OICluster) {
	type oiRec struct {
		strike float64
		oi     int64
	}

	recs := make([]oiRec, 0, len(strikes))
	for _, strike := range strikes {
		recs = append(recs, oiRec{strike, oiByStrike[strike]})
	}
	sort.Slice(recs, func(i, j int) bool {
		return recs[i].oi > recs[j].oi
	})

	if len(recs) < n {
		n = len(recs)
	}

	maxOI := float64(recs[0].oi)
	clusters := make([]types.OICluster, n)

	for i := 0; i < n; i++ {
		strike := recs[i].strike
		oi := recs[i].oi

		hasGEX := gexStrikes[strike] != 0
		hasDEX := dexStrikes[strike] != 0

		confluentScore := 0
		if hasGEX {
			confluentScore++
		}
		if hasDEX {
			confluentScore++
		}
		if oi > int64(maxOI*0.5) {
			confluentScore++
		}

		clusters[i] = types.OICluster{
			Strike:           strike,
			TotalOI:          oi,
			Rank:             i + 1,
			NormalizedScore:  math.Round((float64(oi)/maxOI)*100) / 100,
			PctOfTotal:       math.Round((float64(oi)/float64(totalOI))*10000) / 100,
			HasGEXConfluence: hasGEX,
			HasDEXConfluence: hasDEX,
			ConfluentScore:   confluentScore,
		}
	}

	return clusters, clusters[0]
}

func safeDist(a, b float64) float64 {
	if a == 0 || b == 0 {
		return 0
	}
	return math.Abs(a - b)
}

func findATMIV(quotes []options.OptionQuote, spotPrice float64) float64 {
	var atmIV float64
	minDist := math.MaxFloat64

	for _, q := range quotes {
		if q.ImpliedVol <= 0 {
			continue
		}
		dist := math.Abs(q.Strike - spotPrice)
		if dist < minDist {
			minDist = dist
			atmIV = q.ImpliedVol
		}
	}

	return atmIV
}
