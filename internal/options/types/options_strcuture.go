package types

import (
	"time"
	"zakaria-tajer/rulex-market-analytics/internal/options"
)

// C) ZERO GAMMA CONTEXT
type ZeroGammaContext struct {
	Strike           options.Strike `json:"Strike"`
	DistanceFromSpot float64        `json:"distanceFromSpot"`
	DistancePct      float64        `json:"distancePct"`
	IsAboveSpot      bool           `json:"isAboveSpot"`
	Regime           string         `json:"regime"`
}

type DDContext struct {
	InsideBand      bool    `json:"insideBand"`
	DistanceToUpper float64 `json:"distanceToUpper"`
	DistanceToLower float64 `json:"distanceToLower"`
	RiskState       string  `json:"riskState"`
}

type OICluster struct {
	Strike           float64 `json:"strike"`
	TotalOI          int64   `json:"totalOI"`
	Rank             int     `json:"rank"`
	NormalizedScore  float64 `json:"normalizedScore"`
	PctOfTotal       float64 `json:"pctOfTotal"`
	HasGEXConfluence bool    `json:"hasGEXConfluence"`
	HasDEXConfluence bool    `json:"hasDEXConfluence"`
	ConfluentScore   int     `json:"confluentScore"`
}

type Market struct {
	Symbol    string    `json:"symbol"`
	SpotPrice float64   `json:"spotPrice"`
	Expiry    time.Time `json:"expiry"`
	Date      time.Time `json:"date"`
}

type Gamma struct {
	TotalGEX       float64            `json:"totalGEX"`
	CallGEX        float64            `json:"callGEX"`
	PutGEX         float64            `json:"putGEX"`
	// CharmExposure: aggregate dollar-delta decay per calendar day from time alone (r=0)
	CharmExposure  float64            `json:"charmExposure"`
	// VannaExposure: aggregate dollar-delta change per 1% move in implied vol (r=0)
	VannaExposure  float64            `json:"vannaExposure"`
	ZeroGamma      float64            `json:"zeroGamma"`
	ZeroGammaCtx   ZeroGammaContext   `json:"zeroGammaContext"`
	PositiveLevels []options.GEXLevel  `json:"positiveLevels"`
	NegativeLevels []options.GEXLevel  `json:"negativeLevels"`
	AllLevels      []options.GEXLevel  `json:"allLevels"`
	MHP            options.MHPLevel    `json:"mhp"`
	WHP            options.MHPLevel    `json:"whp"`
	// Per-strike greek concentration — top 3 by absolute magnitude
	TopCharmStrikes []options.GreekLevel `json:"topCharmStrikes"`
	TopVannaStrikes []options.GreekLevel `json:"topVannaStrikes"`
}

type Delta struct {
	TotalDEX          float64            `json:"totalDEX"`
	CallDEX           float64            `json:"callDEX"`
	PutDEX            float64            `json:"putDEX"`
	PositiveDEXLevels []options.DEXLevel `json:"positiveLevels"`
	NegativeDEXLevels []options.DEXLevel `json:"negativeLevels"`
	AllDEXLevels      []options.DEXLevel `json:"allDEXLevels"`
}

type Positioning struct {
	OIClusters        []OICluster `json:"oiClusters"`
	MaxCluster        OICluster   `json:"maxCluster"`
	TotalVolume       int64       `json:"totalVolume"`
	TotalOpenInterest int64       `json:"totalOpenInterest"`
	PutCallRatio      float64     `json:"putCallRatio"`  // OI-based (lagging)
	CallVolume        int64       `json:"callVolume"`
	PutVolume         int64       `json:"putVolume"`
	VolumePCRatio     float64     `json:"volumePCRatio"` // volume-based (intraday)
}

type Risk struct {
	DDBands   []options.DDBand `json:"ddBands"`
	DDContext DDContext        `json:"ddContext"`
}

// ExpiryContext describes time-decay risk as expiry approaches.
// DTE drives charm and vanna sensitivity — both accelerate sharply inside 7 DTE.
type ExpiryContext struct {
	DaysToExpiry  int     `json:"daysToExpiry"`
	HoursToExpiry float64 `json:"hoursToExpiry"`
	CharmRisk     string  `json:"charmRisk"`    // LOW | MEDIUM | HIGH
	VannaRisk     string  `json:"vannaRisk"`    // LOW | MEDIUM | HIGH
	ExpiryRegime  string  `json:"expiryRegime"` // NORMAL | DECAY | PINNING
}

type GEXResult struct {
	Market        Market        `json:"market"`
	Gamma         Gamma         `json:"gamma"`
	Delta         Delta         `json:"delta"`
	Positioning   Positioning   `json:"positioning"`
	Risk          Risk          `json:"risk"`
	ExpiryContext ExpiryContext `json:"expiryContext"`
	UpdatedAt     time.Time     `json:"updatedAt"`
}

type SetupGrade string

const (
	GradeAPlus SetupGrade = "A+" // High conviction — risk 2% of account
	GradeA     SetupGrade = "A"  // Normal conviction — risk 1% of account
	GradeB     SetupGrade = "B"  // Suboptimal — risk 0.5% of account
	GradeC     SetupGrade = "C"  // Do not trade — too weak
)

type RiskModel struct {
	Grade          SetupGrade     `json:"grade"`
	AccountRiskPct float64        `json:"accountRiskPct"` // 0.0 to 2.0
	Rationale      string         `json:"rationale"`
	WeakPoints     []string       `json:"weakPoints,omitempty"` // populated for B and C
	ScoreBreakdown ScoreBreakdown `json:"scoreBreakdown"`
}

type ScoreBreakdown struct {
	Confidence      int `json:"confidence"`      // 0-100 from playbook engine
	ConditionsMet   int `json:"conditionsMet"`   // how many entry conditions passed
	ConditionsTotal int `json:"conditionsTotal"` // total entry conditions
	RegimeBonus     int `json:"regimeBonus"`     // +points if regime matches setup type
	RMultiple       int `json:"rMultiple"`       // +points if T1 is >= 1.5R
	Total           int `json:"total"`           // final combined score 0-100
}
