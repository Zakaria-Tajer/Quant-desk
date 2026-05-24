package types

import "time"

// CombinedOptionEntry merges price data + greeks/volatility into one struct
type CombinedOptionEntry struct {
	// --- from price endpoint ---
	Strike       float64 `json:"strike"`
	OpenPrice    float64 `json:"openPrice"`
	HighPrice    float64 `json:"highPrice"`
	LowPrice     float64 `json:"lowPrice"`
	LastPrice    float64 `json:"lastPrice"`
	PriceChange  float64 `json:"priceChange"`
	BidPrice     float64 `json:"bidPrice"`
	AskPrice     float64 `json:"askPrice"`
	Volume       *int64  `json:"volume"`
	OpenInterest *int64  `json:"openInterest"`
	Premium      float64 `json:"premium"`
	TradeTime    string  `json:"tradeTime"`
	LongSymbol   string  `json:"longSymbol"`
	OptionType   string  `json:"optionType"`
	Symbol       string  `json:"symbol"`
	SymbolCode   string  `json:"symbolCode"`
	SymbolType   int     `json:"symbolType"`
	Expiry       string  `json:"expiry"`

	// --- from greeks endpoint ---
	StrikePrice           float64 `json:"strikePrice"`
	OptImpliedVolatility  float64 `json:"optImpliedVolatility"`
	Delta                 float64 `json:"delta"`
	Gamma                 float64 `json:"gamma"`
	Theta                 float64 `json:"theta"`
	Vega                  float64 `json:"vega"`
	ImpliedVolatilitySkew float64 `json:"impliedVolatilitySkew"`
}

// CombinedOptionsData holds Call and Put slices of the combined struct
type CombinedOptionsData struct {
	Call []CombinedOptionEntry `json:"Call"`
	Put  []CombinedOptionEntry `json:"Put"`
}

// CombinedApiResponse is the final return type
type CombinedApiResponse struct {
	Count int                 `json:"count"`
	Total int                 `json:"total"`
	Data  CombinedOptionsData `json:"data"`
}

type RawPriceValues struct {
	Strike       float64 `json:"strike"`
	OpenPrice    float64 `json:"openPrice"`
	HighPrice    float64 `json:"highPrice"`
	LowPrice     float64 `json:"lowPrice"`
	LastPrice    float64 `json:"lastPrice"`
	PriceChange  float64 `json:"priceChange"`
	BidPrice     float64 `json:"bidPrice"`
	AskPrice     float64 `json:"askPrice"`
	Volume       *int64  `json:"volume"`
	OpenInterest *int64  `json:"openInterest"`
	Premium      float64 `json:"premium"`
	TradeTime    int64   `json:"tradeTime"`
	LongSymbol   string  `json:"longSymbol"`
	OptionType   string  `json:"optionType"`
	Symbol       string  `json:"symbol"`
	SymbolCode   string  `json:"symbolCode"`
	SymbolType   int     `json:"symbolType"`
}
type RawGreeksValues struct {
	StrikePrice           float64 `json:"strikePrice"`
	OptionType            string  `json:"optionType"`
	LastPrice             float64 `json:"lastPrice"`
	OptImpliedVolatility  float64 `json:"optImpliedVolatility"`
	Delta                 float64 `json:"delta"`
	Gamma                 float64 `json:"gamma"`
	Theta                 float64 `json:"theta"`
	Vega                  float64 `json:"vega"`
	ImpliedVolatilitySkew float64 `json:"impliedVolatilitySkew"`
	TradeTime             int64   `json:"tradeTime"`
	LongSymbol            string  `json:"longSymbol"`
	SymbolCode            string  `json:"symbolCode"`
	SymbolType            int     `json:"symbolType"`
}

type RawPriceEntry struct {
	Raw RawPriceValues `json:"raw"`
}

type RawPriceOptionsData struct {
	Call []RawPriceEntry `json:"Call"`
	Put  []RawPriceEntry `json:"Put"`
}

type RawPriceApiResponse struct {
	Count int                 `json:"count"`
	Total int                 `json:"total"`
	Data  RawPriceOptionsData `json:"data"`
}
type RawGreeksEntry struct {
	Raw RawGreeksValues `json:"raw"`
}

type RawGreeksOptionsData struct {
	Call []RawGreeksEntry `json:"Call"`
	Put  []RawGreeksEntry `json:"Put"`
}

type RawGreeksApiResponse struct {
	Count int                  `json:"count"`
	Total int                  `json:"total"`
	Data  RawGreeksOptionsData `json:"data"`
}

// Contracts Data

type ContractEntry struct {
	Symbol         string  `json:"symbol"`
	ContractSymbol string  `json:"contractSymbol"`
	LastPrice      float64 `json:"lastPrice"`

	PriceChange        float64 `json:"priceChange"`
	OpenPrice          float64 `json:"openPrice"`
	HighPrice          float64 `json:"highPrice"`
	LowPrice           float64 `json:"lowPrice"`
	PreviousPriceClose float64 `json:"previousPrice"`
	Volume             float64 `json:"volume"`
	OpenInterest       float64 `json:"openInterest"`
	TradeTime          float64 `json:"tradeTime"`
	SymbolCode         string  `json:"symbolCode"`
	SymbolType         int     `json:"symbolType"`
	HasOptions         bool    `json:"hasOptions"`
}

// ContractsResponse is the final return type
type ContractsResponse struct {
	Count int             `json:"count"`
	Total int             `json:"total"`
	Data  []ContractEntry `json:"data"`
}

type RawContractEntry struct {
	Raw ContractEntry `json:"raw"`
}

type RawContractsResponse struct {
	Count int                `json:"count"`
	Total int                `json:"total"`
	Data  []RawContractEntry `json:"data"`
}

type ComputeRequest struct {
	// !! actual symbol name that we are targeting
	Symbol string `json:"symbol"`
	// !! Getting the symbol from the futures.json file
	ConfigSymbol string `json:"configSymbol"`
	// !! Where to get the symbol expiration contract
	Contract string `json:"contract"`

	Offset float64 `json:"offset"`
	NyOpen bool    `json:"nyopen"`

	// !! EOM contract symbol
	EOMContract string `json:"eom"`
	// !! Monthly contract
	MonthlyContract string  `json:"monthly_contract"`
	PreviousClose   float64 `json:"prev_close"`
}

type DDRatioRequestBody struct {
	Token string `json:"token"`
}

type DDRatioResponseBody struct {
	Total     int       `json:"total"`
	Bulls     int       `json:"bulls"`
	Bears     int       `json:"bears"`
	Universe  int       `json:"universe"`
	DDRatio   float64   `json:"ddratio"`
	Done      string    `json:"done"`
	StartedAt time.Time `json:"startedAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
	Error     string    `json:"error,omitempty"`
}

// Options data structure
