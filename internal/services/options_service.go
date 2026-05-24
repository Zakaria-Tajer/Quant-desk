package services

import (
	"fmt"
	"zakaria-tajer/rulex-market-analytics/config"
	"zakaria-tajer/rulex-market-analytics/internal/options/types"
)

type OptionsService struct {
}

func NewOptionService() *OptionsService {
	return &OptionsService{}
}

func (op *OptionsService) FetchOptionsPrice(token string, cookie string, cfg *config.FuturesConfig, requestParams types.ComputeRequest) (*types.RawPriceApiResponse, error) {
	ep, err := cfg.Futures[requestParams.ConfigSymbol].GetEndpoint("options_data", requestParams.Symbol, requestParams.Contract)
	if err != nil {
		return nil, fmt.Errorf("getting endpoint config: %w", err)
	}

	rawURL := cfg.Futures[requestParams.ConfigSymbol].API.BaseURL + ep.Url

	req, err := NewBarchartRequest(rawURL, token, cookie, cfg.Futures[requestParams.ConfigSymbol].API.BaseURL+ep.Referer)
	if err != nil {
		return nil, fmt.Errorf("creating price request: %w", err)
	}

	req.Header.Set("path", ep.Path)
	return doRequest[types.RawPriceApiResponse](req)
}

func (op *OptionsService) FetchOptionsGreeks(token string, cookie string, cfg *config.FuturesConfig, requestParams types.ComputeRequest) (*types.RawGreeksApiResponse, error) {
	ep, err := cfg.Futures[requestParams.ConfigSymbol].GetEndpoint("options_greeks", requestParams.Symbol, requestParams.Contract)
	if err != nil {
		return nil, fmt.Errorf("getting endpoint config: %w", err)
	}

	rawURL := cfg.Futures[requestParams.ConfigSymbol].API.BaseURL + ep.Url

	req, err := NewBarchartRequest(rawURL, token, cookie, cfg.Futures[requestParams.ConfigSymbol].API.BaseURL+ep.Referer)
	if err != nil {
		return nil, fmt.Errorf("creating price request: %w", err)
	}

	req.Header.Set("path", ep.Path)

	return doRequest[types.RawGreeksApiResponse](req)
}

func (op *OptionsService) FetchMhOptions(token string, cookie string, cfg *config.FuturesConfig, requestParams types.ComputeRequest) (*types.RawPriceApiResponse, error) {
	ep, err := cfg.Futures[requestParams.ConfigSymbol].GetEndpoint("options_data", requestParams.Symbol, requestParams.MonthlyContract)
	if err != nil {
		return nil, fmt.Errorf("getting endpoint config: %w", err)
	}

	rawURL := cfg.Futures[requestParams.ConfigSymbol].API.BaseURL + ep.Url
	req, err := NewBarchartRequest(rawURL, token, cookie, cfg.Futures[requestParams.ConfigSymbol].API.BaseURL+ep.Referer)
	if err != nil {
		return nil, fmt.Errorf("creating price request: %w", err)
	}

	fmt.Println("URl:", rawURL)

	req.Header.Set("path", ep.Path)
	return doRequest[types.RawPriceApiResponse](req)
}

func (op *OptionsService) FetchMhOptionsGreeks(token string, cookie string, cfg *config.FuturesConfig, requestParams types.ComputeRequest) (*types.RawGreeksApiResponse, error) {
	ep, err := cfg.Futures[requestParams.ConfigSymbol].GetEndpoint("options_greeks", requestParams.Symbol, requestParams.MonthlyContract)
	if err != nil {
		return nil, fmt.Errorf("getting endpoint config: %w", err)
	}

	rawURL := cfg.Futures[requestParams.ConfigSymbol].API.BaseURL + ep.Url

	req, err := NewBarchartRequest(rawURL, token, cookie, cfg.Futures[requestParams.ConfigSymbol].API.BaseURL+ep.Referer)
	if err != nil {
		return nil, fmt.Errorf("creating price request: %w", err)
	}

	req.Header.Set("path", ep.Path)
	return doRequest[types.RawGreeksApiResponse](req)
}

func (op *OptionsService) FetchMonthlyOptionsPrice(token string, cookie string, cfg *config.FuturesConfig, requestParams types.ComputeRequest) (*types.RawPriceApiResponse, error) {
	ep, err := cfg.Futures[requestParams.ConfigSymbol].GetEndpoint("options_data", requestParams.Symbol, requestParams.Contract)
	if err != nil {
		return nil, fmt.Errorf("getting endpoint config: %w", err)
	}

	rawURL := cfg.Futures[requestParams.ConfigSymbol].API.BaseURL + ep.Url

	req, err := NewBarchartRequest(rawURL, token, cookie, cfg.Futures[requestParams.ConfigSymbol].API.BaseURL+ep.Referer)
	if err != nil {
		return nil, fmt.Errorf("creating price request: %w", err)
	}

	req.Header.Set("path", ep.Path)
	return doRequest[types.RawPriceApiResponse](req)
}

func (op *OptionsService) FetchMonthlyOptionsGreeks(token string, cookie string, cfg *config.FuturesConfig, requestParams types.ComputeRequest) (*types.RawGreeksApiResponse, error) {
	ep, err := cfg.Futures[requestParams.ConfigSymbol].GetEndpoint("options_greeks", requestParams.Symbol, requestParams.Contract)
	if err != nil {
		return nil, fmt.Errorf("getting endpoint config: %w", err)
	}

	rawURL := cfg.Futures[requestParams.ConfigSymbol].API.BaseURL + ep.Url

	req, err := NewBarchartRequest(rawURL, token, cookie, cfg.Futures[requestParams.ConfigSymbol].API.BaseURL+ep.Referer)
	if err != nil {
		return nil, fmt.Errorf("creating price request: %w", err)
	}

	req.Header.Set("path", ep.Path)

	return doRequest[types.RawGreeksApiResponse](req)
}
