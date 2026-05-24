package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"zakaria-tajer/rulex-market-analytics/internal/options"
)

type EndpointConfig struct {
	Referer string `json:"referer"`
	Url     string `json:"url"`
	Path    string `json:"path"`
}

type APIConfig struct {
	BaseURL   string                    `json:"base_url"`
	Endpoints map[string]EndpointConfig `json:"endpoints"`
}

type FutureConfig struct {
	Name               string                    `json:"name"`
	Exchange           string                    `json:"exchange"`
	TickSize           float64                   `json:"tick_size"`
	TickValue          float64                   `json:"tick_value"`
	ContractSize       float64                   `json:"contract_size"`
	Months             []string                  `json:"months"`
	MarginRequirements options.MarginRequirement `json:"margin_requirements"`
	API                APIConfig                 `json:"api"`
}

type FuturesConfig struct {
	Futures map[string]FutureConfig `json:"futures"`
}

// Load reads the config file from disk
func Load(path string) (*FuturesConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg FuturesConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	return &cfg, nil
}

// GetEndpoint returns a resolved endpoint with {SYMBOL} and {CONTRACT} replaced
func (f FutureConfig) GetEndpoint(name string, symbol string, contract string) (EndpointConfig, error) {
	ep, ok := f.API.Endpoints[name]
	if !ok {
		return EndpointConfig{}, fmt.Errorf("endpoint %s not found", name)
	}

	replacer := strings.NewReplacer(
		"{SYMBOL}", symbol,
		"{CONTRACT}", contract,
	)

	return EndpointConfig{
		Referer: replacer.Replace(ep.Referer),
		Url:     replacer.Replace(ep.Url),
		Path:    replacer.Replace(ep.Path),
	}, nil
}
