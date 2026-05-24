package options

import (
	"fmt"
	"time"
)

// OptionQuote represents a single options contract with all fields needed for GEX calculation.
type OptionQuote struct {
	Symbol       string    // Underlying symbol (ES, NQ, etc.)
	Strike       float64   // Strike price
	Expiry       time.Time // Expiration date
	Type         string    // "C" for call, "P" for put
	Bid          float64   // Bid price
	Ask          float64   // Ask price
	Last         float64   // Last traded price
	Volume       int64     // Daily volume
	OpenInterest int64     // Open interest (contracts)
	ImpliedVol   float64   // Implied volatility (decimal, e.g., 0.20)
	Delta        float64   // Delta (Greek)
	Gamma        float64   // Gamma (Greek)
	Theta        float64   // Theta (Greek)
	Vega         float64   // Vega (Greek)
	Rho          float64   // Rho (Greek)
}

type GEXResult struct {
	Symbol    string
	Date      time.Time // Date of the options data
	Expiry    time.Time // Expiry used for calculation (front-month)
	SpotPrice float64   // Underlying price at time of calculation

	TotalGEX float64 // Sum of all strikes' GEX

	ZeroGamma float64 // The equilibrium magnet level

	PositiveLevels []GEXLevel
	NegativeLevels []GEXLevel

	OIClusters []OILevel

	// Market metrics
	PutCallRatio      float64 // Total put OI / total call OI
	TotalVolume       int64   // Sum of all option volume
	TotalOpenInterest int64   // Sum of all option OI
	UpdatedAt         time.Time

	// Delta Exposure (DEX) - directional market maker positioning
	TotalDEX float64 // Net DEX (positive = long, negative = short)
	// Top DEX levels show where directional bets are concentrated
	PositiveDEXLevels []DEXLevel // Call-heavy strikes
	NegativeDEXLevels []DEXLevel // Put-heavy strikes
	DDBands           []DDBand
	DDRatio           DDRatioState
	MHP               MHPLevel
}

type DDBand struct {
	Upper          float64
	Lower          float64
	RiskInterval   float64
	PrevClose      float64
	ATMIV          float64
	OvernightHours float64
	Label          string
	RiskState      string
}

type MarginRequirement struct {
	MaintenanceLong  float64
	MaintenanceShort float64
	Multiplier       float64
}

type DDRatioState struct {
	DDRatio float64
	Open    bool
}
type Strike float64

func (s Strike) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%2f", float64(s))), nil
}

type GEXLevel struct {
	Strike Strike  `json:"Strike"`
	GEX    float64 `json:"GEX"`
	Label  string  `json:"Label"`
}

type OILevel struct {
	Strike  Strike `json:"strike"`
	TotalOI int64  `json:"totalOI"`
}

type DEXLevel struct {
	Strike Strike  `json:"Strike"`
	DEX    float64 `json:"DEX"`
	Label  string  `json:"Label"`
}

type GreekLevel struct {
	Strike      Strike  `json:"Strike"`
	Value       float64 `json:"Value"`       // signed net (normalized: /365 for charm, /100 for vanna)
	AbsValue    float64 `json:"AbsValue"`
	Label       string  `json:"Label"`
	IsAboveSpot bool    `json:"IsAboveSpot"`
	DistToSpot  float64 `json:"DistToSpot"`
}

type MHPLevel struct {
	Strike           Strike  `json:"Strike"`
	GEX              float64 `json:"GEX"`
	DEX              float64 `json:"DEX"`
	Type             string  `json:"Type"`
	ExpectedBehavior string  `json:"ExpectedBehavior"`
	Direction        string  `json:"Direction"`
	DistToSpot       float64 `json:"DistToSpot"`
	IsAboveSpot      bool    `json:"IsAboveSpot"`
	BullishStrike    Strike  `json:"BullishStrike"` // fix
	BullishGEX       float64 `json:"BullishGEX"`
	BearishStrike    Strike  `json:"BearishStrike"` // fix
	BearishGEX       float64 `json:"BearishGEX"`
}
