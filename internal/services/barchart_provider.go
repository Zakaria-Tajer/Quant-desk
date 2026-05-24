package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"zakaria-tajer/rulex-market-analytics/config"
	"zakaria-tajer/rulex-market-analytics/internal/barchart"
	"zakaria-tajer/rulex-market-analytics/internal/gex"
	"zakaria-tajer/rulex-market-analytics/internal/options"
	"zakaria-tajer/rulex-market-analytics/internal/options/types"
	"zakaria-tajer/rulex-market-analytics/utils"
)

type BarchartProviderService struct {
	Margins          map[string]options.MarginRequirement
	Config           *config.FuturesConfig
	OptionsService   *OptionsService
	ContractsService *ContractsService
}
type contractsResult struct {
	data *types.RawContractsResponse
	err  error
}

func NewBarChartService(cfg *config.FuturesConfig, optionsPriceService *OptionsService, contractService *ContractsService) *BarchartProviderService {
	return &BarchartProviderService{
		Config:           cfg,
		ContractsService: contractService,
		OptionsService:   optionsPriceService,
	}
}

func NewBarchartRequest(rawURL string, token string, cookie string, referer string) (*http.Request, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("accept-language", "en-US,en;q=0.7")
	req.Header.Set("cookie", cookie)
	req.Header.Set("host", "www.barchart.com")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", referer)
	req.Header.Set("sec-ch-ua", "\"Chromium\";v=\"146\", \"Not-A.Brand\";v=\"24\", \"Brave\";v=\"146\"")
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", "\"Linux\"")
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("sec-gpc", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36")
	req.Header.Set("x-xsrf-token", token)

	return req, nil
}

// doRequest is a generic helper to execute an HTTP request and unmarshal JSON
func doRequest[T any](req *http.Request) (*T, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %s: %s", resp.Status, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading body failed: %w", err)
	}

	var result T
	if err = json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("json unmarshal failed: %w", err)
	}

	return &result, nil
}

func buildGreeksMap(entries []types.RawGreeksEntry) map[string]types.RawGreeksValues {
	m := make(map[string]types.RawGreeksValues, len(entries))
	for _, e := range entries {
		m[e.Raw.LongSymbol] = e.Raw
	}
	return m
}

func mergeEntries(p types.RawPriceValues, greeksMap map[string]types.RawGreeksValues) types.CombinedOptionEntry {
	g := greeksMap[p.LongSymbol]

	return types.CombinedOptionEntry{
		StrikePrice:           p.Strike,
		OpenPrice:             p.OpenPrice,
		HighPrice:             p.HighPrice,
		LowPrice:              p.LowPrice,
		LastPrice:             p.LastPrice,
		PriceChange:           p.PriceChange,
		BidPrice:              p.BidPrice,
		AskPrice:              p.AskPrice,
		Volume:                p.Volume,
		OpenInterest:          p.OpenInterest,
		Premium:               p.Premium,
		TradeTime:             time.Unix(p.TradeTime, 0).UTC().Format("01/02/06"),
		LongSymbol:            p.LongSymbol,
		OptionType:            p.OptionType,
		Symbol:                p.Symbol,
		SymbolCode:            p.SymbolCode,
		SymbolType:            p.SymbolType,
		OptImpliedVolatility:  g.OptImpliedVolatility,
		Delta:                 g.Delta,
		Gamma:                 g.Gamma,
		Theta:                 g.Theta,
		Vega:                  g.Vega,
		ImpliedVolatilitySkew: g.ImpliedVolatilitySkew,
	}
}

func (br *BarchartProviderService) ComputeGEX(token string, cookie string, requestData types.ComputeRequest, getCredentials func() (string, string), onUnauthorized func() error) (*types.GEXResult, error) {

	weekly, secondary, symbolData, expiry, err := br.FetchAllData(token, cookie, requestData)

	if err != nil {
		return nil, err
	}

	spotCh := utils.PollSpotPrice(getCredentials, onUnauthorized, requestData.Symbol, 120*time.Second)
	spot := <-spotCh
	weeklyQuotes := barchart.MapToOptionQuotes(symbolData[0].Symbol, expiry, weekly)

	weeklyQuotes = barchart.NearMoneyFilter(weeklyQuotes, spot, 0.10)
	weeklyQuotes = barchart.GammaThresholdFilter(weeklyQuotes, 0.0001)

	oiQuotes := barchart.NearMoneyFilter(weeklyQuotes, spot, 0.10)
	oiQuotes = barchart.GammaThresholdFilter(oiQuotes, 0.0001)

	if len(weeklyQuotes) == 0 {
		return nil, fmt.Errorf("no weekly quotes after filtering")
	}

	expirtContract := requestData.EOMContract
	prvClose := 0.0
	if requestData.EOMContract == "" {
		expirtContract = requestData.MonthlyContract
		prvClose = requestData.PreviousClose
	}

	secondaryExpiry, err := barchart.ParseExpiryFromSymbol(expirtContract)
	if err != nil {
		return nil, fmt.Errorf("parsing EOM expiry: %w", err)
	}

	mQuotes := barchart.MapToOptionQuotes(symbolData[0].Symbol, secondaryExpiry, secondary)
	mQuotes = barchart.NearMoneyFilter(mQuotes, spot, 0.15)
	mQuotes = barchart.GammaThresholdFilter(mQuotes, 0.0001)

	margin, ok := br.Config.Futures[requestData.ConfigSymbol]
	if !ok {
		return nil, fmt.Errorf("no margin config for symbol %s", requestData.Symbol)
	}

	calc := gex.NewCalculator()

	if prvClose != 0 {
		return calc.NewCalculator(
			context.Background(),
			weeklyQuotes,
			mQuotes,
			spot,
			prvClose,
			margin.MarginRequirements,
			false,
			requestData.NyOpen,
			expiry,
		)
	}
	return calc.NewCalculator(
		context.Background(),
		weeklyQuotes,
		mQuotes,
		spot,
		symbolData[0].PreviousPriceClose,
		margin.MarginRequirements,
		false,
		requestData.NyOpen,
		expiry,
	)

}

type secondaryResult struct {
	price  *types.RawPriceApiResponse
	greeks *types.RawGreeksApiResponse
	err    error
}

func (br *BarchartProviderService) fetchSecondary(
	token, cookie string,
	req types.ComputeRequest,
) <-chan secondaryResult {
	ch := make(chan secondaryResult, 1)

	go func() {
		type priceResult struct {
			data *types.RawPriceApiResponse
			err  error
		}
		type greeksResult struct {
			data *types.RawGreeksApiResponse
			err  error
		}

		priceCh := make(chan priceResult, 1)
		greeksCh := make(chan greeksResult, 1)

		go func() {
			data, err := br.OptionsService.FetchMhOptions(token, cookie, br.Config, req)
			priceCh <- priceResult{data, err}
		}()
		go func() {
			data, err := br.OptionsService.FetchMhOptionsGreeks(token, cookie, br.Config, req)
			greeksCh <- greeksResult{data, err}
		}()

		p := <-priceCh
		if p.err != nil {
			ch <- secondaryResult{err: fmt.Errorf("secondary price fetch failed: %w", p.err)}
			return
		}
		g := <-greeksCh
		if g.err != nil {
			ch <- secondaryResult{err: fmt.Errorf("secondary greeks fetch failed: %w", g.err)}
			return
		}
		ch <- secondaryResult{price: p.data, greeks: g.data}
	}()

	return ch
}

func (br *BarchartProviderService) FetchAllData(
	token, cookie string,
	req types.ComputeRequest,
) (
	*types.CombinedApiResponse,
	*types.CombinedApiResponse,
	[]types.ContractEntry,
	time.Time,
	error,
) {
	type priceResult struct {
		data *types.RawPriceApiResponse
		err  error
	}
	type greeksResult struct {
		data *types.RawGreeksApiResponse
		err  error
	}
	type contractsResult struct {
		data   []types.ContractEntry
		expiry time.Time
		err    error
	}

	weeklyPriceCh := make(chan priceResult, 1)
	weeklyGreeksCh := make(chan greeksResult, 1)
	contractsCh := make(chan contractsResult, 1)

	go func() {
		data, err := br.OptionsService.FetchOptionsPrice(token, cookie, br.Config, req)
		weeklyPriceCh <- priceResult{data, err}
	}()
	go func() {
		data, err := br.OptionsService.FetchOptionsGreeks(token, cookie, br.Config, req)
		weeklyGreeksCh <- greeksResult{data, err}
	}()
	go func() {
		data, expiry, err := br.ContractsService.getCurrentSymbolData(token, cookie, req)
		contractsCh <- contractsResult{data, expiry, err}
	}()

	secondaryCh := br.fetchSecondary(token, cookie, req)

	wp := <-weeklyPriceCh
	if wp.err != nil {
		return nil, nil, nil, time.Time{}, fmt.Errorf("weekly price fetch failed: %w", wp.err)
	}
	wg := <-weeklyGreeksCh
	if wg.err != nil {
		return nil, nil, nil, time.Time{}, fmt.Errorf("weekly greeks fetch failed: %w", wg.err)
	}
	cr := <-contractsCh
	if cr.err != nil {
		return nil, nil, nil, time.Time{}, fmt.Errorf("contracts fetch failed: %w", cr.err)
	}
	sr := <-secondaryCh
	if sr.err != nil {
		return nil, nil, nil, time.Time{}, sr.err
	}

	weekly := mergeCombined(wp.data, wg.data)
	secondary := mergeCombined(sr.price, sr.greeks)

	return weekly, secondary, cr.data, cr.expiry, nil
}
func mergeCombined(price *types.RawPriceApiResponse, greeks *types.RawGreeksApiResponse) *types.CombinedApiResponse {
	callGreeksMap := buildGreeksMap(greeks.Data.Call)
	putGreeksMap := buildGreeksMap(greeks.Data.Put)

	out := &types.CombinedApiResponse{
		Count: price.Count,
		Total: price.Total,
	}
	for _, item := range price.Data.Call {
		out.Data.Call = append(out.Data.Call, mergeEntries(item.Raw, callGreeksMap))
	}
	for _, item := range price.Data.Put {
		out.Data.Put = append(out.Data.Put, mergeEntries(item.Raw, putGreeksMap))
	}
	return out
}

func (br *BarchartProviderService) ComputeMonthlyGEX(token string, cookie string, requestData types.ComputeRequest) (*types.GEXResult, error) {

	weekly, symbolData, expiry, err := br.FetchMonthlyData(token, cookie, requestData)

	if err != nil {
		return nil, err
	}

	monthlyQuotes := barchart.MapToOptionQuotes(symbolData[0].Symbol, expiry, weekly)

	monthlyQuotes = barchart.NearMoneyFilter(monthlyQuotes, symbolData[0].LastPrice, 0.10)
	monthlyQuotes = barchart.GammaThresholdFilter(monthlyQuotes, 0.0001)

	if len(monthlyQuotes) == 0 {
		return nil, fmt.Errorf("no weekly quotes after filtering")
	}

	margin, ok := br.Config.Futures[requestData.ConfigSymbol]
	if !ok {
		return nil, fmt.Errorf("no margin config for symbol %s", requestData.Symbol)
	}

	calc := gex.NewCalculator()
	return calc.MonthlyCalculator(
		context.Background(),
		monthlyQuotes,
		symbolData[0].LastPrice,
		symbolData[0].PreviousPriceClose,
		margin.MarginRequirements,
		false,
		requestData.NyOpen,
		expiry,
	)
}

func (br *BarchartProviderService) FetchMonthlyData(token string, cookie string, req types.ComputeRequest) (
	*types.CombinedApiResponse,
	[]types.ContractEntry,
	time.Time,
	error,
) {
	type priceResult struct {
		data *types.RawPriceApiResponse
		err  error
	}
	type greeksResult struct {
		data *types.RawGreeksApiResponse
		err  error
	}
	type contractsResult struct {
		data   []types.ContractEntry
		expiry time.Time
		err    error
	}

	monthlyPriceCh := make(chan priceResult, 1)
	monthlyGreeksCh := make(chan greeksResult, 1)

	contractsCh := make(chan contractsResult, 1)

	go func() {
		data, err := br.OptionsService.FetchMonthlyOptionsPrice(token, cookie, br.Config, req)
		monthlyPriceCh <- priceResult{data, err}
	}()

	go func() {
		data, err := br.OptionsService.FetchMonthlyOptionsGreeks(token, cookie, br.Config, req)
		monthlyGreeksCh <- greeksResult{data, err}
	}()

	go func() {
		data, expiry, err := br.ContractsService.getCurrentSymbolData(token, cookie, req)
		contractsCh <- contractsResult{data, expiry, err}
	}()

	wp := <-monthlyPriceCh
	if wp.err != nil {
		return nil, nil, time.Time{}, fmt.Errorf("monthly price fetch failed: %w", wp.err)
	}
	if wp.data == nil {
		return nil, nil, time.Time{}, fmt.Errorf("monthly price data is nil")
	}

	wg := <-monthlyGreeksCh
	if wg.err != nil {
		return nil, nil, time.Time{}, fmt.Errorf("monthly greeks fetch failed: %w", wg.err)
	}
	if wg.data == nil {
		return nil, nil, time.Time{}, fmt.Errorf("monthly greeks data is nil")
	}

	cr := <-contractsCh
	if cr.err != nil {
		return nil, nil, time.Time{}, fmt.Errorf("contracts fetch failed: %w", cr.err)
	}

	weeklyCallGreeksMap := buildGreeksMap(wg.data.Data.Call)
	weeklyPutGreeksMap := buildGreeksMap(wg.data.Data.Put)

	weekly := &types.CombinedApiResponse{
		Count: wp.data.Count,
		Total: wp.data.Total,
	}
	for _, item := range wp.data.Data.Call {
		weekly.Data.Call = append(weekly.Data.Call, mergeEntries(item.Raw, weeklyCallGreeksMap))
	}
	for _, item := range wp.data.Data.Put {
		weekly.Data.Put = append(weekly.Data.Put, mergeEntries(item.Raw, weeklyPutGreeksMap))
	}

	return weekly, cr.data, cr.expiry, nil
}
