package services

import (
	"fmt"
	"time"
	"zakaria-tajer/rulex-market-analytics/config"
	"zakaria-tajer/rulex-market-analytics/internal/barchart"
	"zakaria-tajer/rulex-market-analytics/internal/options/types"
)

type ContractsService struct {
	Config *config.FuturesConfig
}

func NewContractsService(cfg *config.FuturesConfig) *ContractsService {
	return &ContractsService{
		Config: cfg,
	}
}

const (
	DXY  = "DXY"
	EURO = "Euro"
	GBP  = "GBP"
)

func (cs *ContractsService) getCurrentSymbolData(token string, cookie string, requestData types.ComputeRequest) ([]types.ContractEntry, time.Time, error) {
	contractsCh := make(chan contractsResult, 1)

	go func() {
		data, err := cs.FetchContractsData(token, cookie, requestData)
		contractsCh <- contractsResult{data, err}
	}()

	cr := <-contractsCh
	if cr.err != nil {
		return nil, time.Time{}, fmt.Errorf("contracts fetch failed: %w", cr.err)
	}
	expiry, err := barchart.ParseExpiryFromSymbol(requestData.Contract)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("parsing expiry from contract %s: %w", requestData.Contract, err)
	}

	var filtered []types.ContractEntry

	targets := []string{requestData.Symbol}
	targetMap := make(map[string]bool, len(targets))
	for _, s := range targets {
		targetMap[s] = true
	}
	if requestData.ConfigSymbol == DXY || requestData.ConfigSymbol == EURO || requestData.ConfigSymbol == GBP {
		for _, c := range cr.data.Data {
			if targetMap[c.Raw.Symbol] && !c.Raw.HasOptions {
				filtered = append(filtered, c.Raw)
			}
		}
		return filtered, expiry, nil

	}

	for _, c := range cr.data.Data {
		if targetMap[c.Raw.Symbol] && c.Raw.HasOptions {
			filtered = append(filtered, c.Raw)
		}
	}

	if len(filtered) == 0 {
		return nil, time.Time{}, fmt.Errorf("none of the target symbols found in contracts")
	}

	return filtered, expiry, nil
}

func (cs *ContractsService) FetchContractsData(token string, cookie string, requestParams types.ComputeRequest) (*types.RawContractsResponse, error) {

	ep, err := cs.Config.Futures[requestParams.ConfigSymbol].GetEndpoint("contracts_data", requestParams.Symbol, requestParams.Contract)
	if err != nil {
		return nil, fmt.Errorf("getting endpoint config: %w", err)
	}

	rawURL := cs.Config.Futures[requestParams.ConfigSymbol].API.BaseURL + ep.Url

	req, err := NewBarchartRequest(rawURL, token, cookie, cs.Config.Futures[requestParams.ConfigSymbol].API.BaseURL+ep.Referer)
	if err != nil {
		return nil, fmt.Errorf("creating price request: %w", err)
	}

	req.Header.Set("path", ep.Path)

	return doRequest[types.RawContractsResponse](req)

}
