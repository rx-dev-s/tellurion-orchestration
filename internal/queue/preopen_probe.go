package queue

// 真实的盘前数据可用性探针（ORCH-V32-P3-PREMARKET-JOB 的真探针接线腿）。
//
// 上游是 data 仓的两条只读兼容端点（`tellurion-data:docs/api-schema.md`）：
//
//	GET  {DATA_URL}/api/v1/trading/calendar?start=YYYY-MM-DD&end=YYYY-MM-DD
//	     ⇒ {"trading_days":["YYYY-MM-DD", ...]}
//	POST {DATA_URL}/api/v1/ohlcv/bulk
//	     body {"symbols":[...],"start_date":"YYYYMMDD","end_date":"YYYYMMDD"}
//	     ⇒ {"results":[{"symbol":"…","ohlcv":[…],"error":"?"}, …]}
//
// 判定口径（本仓只回答「有没有」，不解释行情内容——价量是否合理归 core）：
//   - 日历不可用 / 形状不符 / 空集 ⇒ 返回错误。调度器把探针错误折成
//     `preopen_probe: …` 缺失项 ⇒ 保守降级，不猜「数据齐备」。
//   - 交易日不在返回的日历里 ⇒ 缺 `trading_calendar:<day>`。
//   - 逐票（按配置顺序）：结果缺失 / `error` 非空 / `ohlcv` 为空 / 最新 bar
//     早于「上一个交易日」⇒ 缺 `ohlcv:<symbol>:<code>`。
//   - 全部齐备 ⇒ 空切片（作业据此判 healthy、不调 core）。
//
// 已知边界：本探针不识别停牌（没有停牌数据源）。最新一根 bar 不到上一个交易日
// 的票一律记为缺失 ⇒ 触发保守降级；宁可多降一次，也不把「没数据」当「正常」。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrPreOpenProbeUnavailable 是盘前探针读不到 data 的交易日历 / 批量行情。
// 调度器不区分具体原因，统一把错误折成缺失项并保守降级。
var ErrPreOpenProbeUnavailable = errors.New("queue: premarket data probe unavailable")

const (
	// preopenProbeDefaultLookbackDays 是行情回看窗口（自然日）：默认 10 天，
	// 足以覆盖周末 + 节假日后的上一个交易日。
	preopenProbeDefaultLookbackDays = 10
	// preopenProbeDefaultTimeout 是单次探针请求的超时。
	preopenProbeDefaultTimeout = 10 * time.Second
	// preopenProbeMaxResponseBytes 是响应体上限（批量日线一屏也远小于 4 MiB）。
	preopenProbeMaxResponseBytes = 4 << 20
)

// PreOpenProbeOptions 是真实探针的可注入项。
type PreOpenProbeOptions struct {
	// Symbols 是盘前要检查的标的（至少一个；按给定顺序产出缺失项）。
	Symbols []string
	// LookbackDays 是行情回看窗口（自然日，<=0 取默认 10）。
	LookbackDays int
	// Timeout 是单次请求超时（<=0 取默认 10s；测试可调小以覆盖超时用例）。
	Timeout time.Duration
}

// HTTPPreOpenProbe 是 PreOpenProbe 的 HTTP 实现。
type HTTPPreOpenProbe struct {
	baseURL      string
	token        string
	symbols      []string
	lookbackDays int
	client       *http.Client
}

var _ PreOpenProbe = (*HTTPPreOpenProbe)(nil)

// NewHTTPPreOpenProbe 构造真实探针。baseURL 非法 / 标的为空 ⇒ 装配期报错
// （不猜地址，也不假装「没有要检查的输入」）。
func NewHTTPPreOpenProbe(baseURL, token string, opts PreOpenProbeOptions) (*HTTPPreOpenProbe, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	parsed, err := url.Parse(base)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("%w: invalid data base url %q", ErrInvalidInput, baseURL)
	}
	symbols := normalizeProbeSymbols(opts.Symbols)
	if len(symbols) == 0 {
		return nil, fmt.Errorf("%w: preopen probe requires at least one symbol to check", ErrInvalidInput)
	}
	lookback := opts.LookbackDays
	if lookback <= 0 {
		lookback = preopenProbeDefaultLookbackDays
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = preopenProbeDefaultTimeout
	}
	return &HTTPPreOpenProbe{
		baseURL:      base,
		token:        strings.TrimSpace(token),
		symbols:      symbols,
		lookbackDays: lookback,
		client:       &http.Client{Timeout: timeout},
	}, nil
}

// MissingInputs 实现 PreOpenProbe。
func (p *HTTPPreOpenProbe) MissingInputs(ctx context.Context, tradingDay time.Time) ([]string, error) {
	day := tradingDay.Format("2006-01-02")
	start := tradingDay.AddDate(0, 0, -p.lookbackDays).Format("2006-01-02")

	days, err := p.tradingDays(ctx, start, day)
	if err != nil {
		return nil, err
	}
	dayMidnight := midnightUTC(tradingDay)
	listed := false
	var expectedLast time.Time
	for _, d := range days {
		dd := midnightUTC(d)
		switch {
		case dd.Equal(dayMidnight):
			listed = true
		case dd.Before(dayMidnight) && dd.After(expectedLast):
			expectedLast = dd
		}
	}
	var missing []string
	if !listed {
		missing = append(missing, "trading_calendar:"+day)
	}
	if expectedLast.IsZero() {
		// 没有「上一个交易日」就无法判定行情是否到最新：这本身是探针失败，
		// 不是「数据齐备」。
		return nil, fmt.Errorf("%w: calendar returned no trading day before %s within [%s,%s]",
			ErrPreOpenProbeUnavailable, day, start, day)
	}

	results, err := p.bulkOHLCV(ctx, tradingDay, p.lookbackDays)
	if err != nil {
		return nil, err
	}
	bySymbol := make(map[string]bulkOHLCVResult, len(results))
	for _, r := range results {
		bySymbol[strings.TrimSpace(r.Symbol)] = r
	}
	for _, symbol := range p.symbols {
		r, ok := bySymbol[symbol]
		switch {
		case !ok:
			missing = append(missing, "ohlcv:"+symbol+":no_result")
		case strings.TrimSpace(r.Error) != "":
			missing = append(missing, "ohlcv:"+symbol+":error")
		case len(r.OHLCV) == 0:
			missing = append(missing, "ohlcv:"+symbol+":no_data")
		default:
			latest := latestBarDate(r.OHLCV)
			if latest.IsZero() || latest.Before(expectedLast) {
				missing = append(missing, "ohlcv:"+symbol+":stale")
			}
		}
	}
	return missing, nil
}

// calendarResponse 是 `GET /api/v1/trading/calendar` 的响应形状。
type calendarResponse struct {
	TradingDays []string `json:"trading_days"`
}

// bulkOHLCVRequest 是 `POST /api/v1/ohlcv/bulk` 的请求形状（只承载查询参数）。
type bulkOHLCVRequest struct {
	Symbols   []string `json:"symbols"`
	StartDate string   `json:"start_date"`
	EndDate   string   `json:"end_date"`
}

// bulkOHLCVResult 是逐票结果；Error 非空时该票不可用，不整体失败。
type bulkOHLCVResult struct {
	Symbol string         `json:"symbol"`
	OHLCV  []bulkOHLCVBar `json:"ohlcv"`
	Error  string         `json:"error,omitempty"`
}

// bulkOHLCVBar 只解出判定新鲜度所需的日期（其余行情字段不读、不解释）。
type bulkOHLCVBar struct {
	Date time.Time `json:"date"`
}

// tradingDays 读 data 的交易日历并解析成日期。
func (p *HTTPPreOpenProbe) tradingDays(ctx context.Context, start, end string) ([]time.Time, error) {
	endpoint := p.baseURL + "/api/v1/trading/calendar?start=" + url.QueryEscape(start) +
		"&end=" + url.QueryEscape(end)
	var body calendarResponse
	if err := p.doJSON(ctx, http.MethodGet, endpoint, nil, &body); err != nil {
		return nil, err
	}
	if len(body.TradingDays) == 0 {
		// 空日历不是「没有交易日」的合法回答：没有它就无法判定行情到没到最新。
		return nil, fmt.Errorf("%w: data returned no trading days for %s..%s",
			ErrPreOpenProbeUnavailable, start, end)
	}
	days := make([]time.Time, 0, len(body.TradingDays))
	for _, s := range body.TradingDays {
		d, err := time.Parse("2006-01-02", s)
		if err != nil {
			return nil, fmt.Errorf("%w: trading day %q is not YYYY-MM-DD: %v",
				ErrPreOpenProbeUnavailable, s, err)
		}
		days = append(days, d.UTC())
	}
	return days, nil
}

// bulkOHLCV 读 data 的批量日线（回看窗口由 lookbackDays 决定）。
func (p *HTTPPreOpenProbe) bulkOHLCV(ctx context.Context, tradingDay time.Time, lookbackDays int) ([]bulkOHLCVResult, error) {
	reqBody := bulkOHLCVRequest{
		Symbols:   p.symbols,
		StartDate: tradingDay.AddDate(0, 0, -lookbackDays).Format("20060102"),
		EndDate:   tradingDay.Format("20060102"),
	}
	endpoint := p.baseURL + "/api/v1/ohlcv/bulk"
	var body struct {
		Results []bulkOHLCVResult `json:"results"`
	}
	if err := p.doJSON(ctx, http.MethodPost, endpoint, reqBody, &body); err != nil {
		return nil, err
	}
	return body.Results, nil
}

// doJSON 是探针共用的请求 / 错误归一：任何传输失败、非 2xx、响应不可解析都折成
// ErrPreOpenProbeUnavailable（调度器据此告警 + 保守降级）。
func (p *HTTPPreOpenProbe) doJSON(ctx context.Context, method, endpoint string, payload, dst any) error {
	var reader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("%w: encode request: %v", ErrPreOpenProbeUnavailable, err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return fmt.Errorf("%w: build request: %v", ErrPreOpenProbeUnavailable, err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if p.token != "" {
		req.Header.Set("Authorization", "Bearer "+p.token)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %s %s: %v", ErrPreOpenProbeUnavailable, method, endpoint, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, preopenProbeMaxResponseBytes))
	if err != nil {
		return fmt.Errorf("%w: read response: %v", ErrPreOpenProbeUnavailable, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%w: %s %s: HTTP %d %s",
			ErrPreOpenProbeUnavailable, method, endpoint, resp.StatusCode, preopenSnippet(raw))
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("%w: decode response: %v", ErrPreOpenProbeUnavailable, err)
	}
	return nil
}

// normalizeProbeSymbols 去空白、去重，保留给定顺序。
func normalizeProbeSymbols(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// midnightUTC 把任意时刻归一成 UTC 零点（日历 / bar 的日期粒度比较）。
func midnightUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// latestBarDate 返回一组 bar 里最新的一根（零值 = 没有可解析的日期）。
func latestBarDate(bars []bulkOHLCVBar) time.Time {
	var latest time.Time
	for _, b := range bars {
		d := midnightUTC(b.Date)
		if d.After(latest) {
			latest = d
		}
	}
	return latest
}
