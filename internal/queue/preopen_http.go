package queue

// 盘前降级入口的 HTTP 客户端（ORCH-V32-P3-PREMARKET-JOB）。
//
// 上游是 core analysis 服务的 service-only 端点：
//
//	POST {CORE_BACKTEST_URL}/api/risk/overnight_degrade
//	body: {"job_kind":"preopen","trading_day":"YYYY-MM-DD",
//	       "triggered_by":"orchestration:preopen","missing_inputs":[...]}
//	200:  {…core 记录的降级决策…}
//	400 invalid_params / 403 非 service / 409 overnight_not_configured /
//	422 overnight_degrade_not_judgeable / 503 overnight_degrade_disabled
//
// 本客户端只搬运、不重算：超时 / 连接失败 / 5xx 折 `ErrPreOpenDegradeUnavailable`
// （作业据此告警 + 结论 failed），4xx 折 `ErrPreOpenDegradeRejected`（请求或部署
// 要改）。错误体截成一行带回，便于分辨「core 没起」还是「这份请求它不收」。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HTTPPreOpenClient 是 PreOpenClient 的 HTTP 实现。
type HTTPPreOpenClient struct {
	baseURL string
	token   string
	client  *http.Client
}

var _ PreOpenClient = (*HTTPPreOpenClient)(nil)

// NewHTTPPreOpenClient 构造客户端。baseURL 空即拒绝（不猜地址）。
func NewHTTPPreOpenClient(baseURL, token string) (*HTTPPreOpenClient, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("%w: core base url is required", ErrPreOpenDegradeRejected)
	}
	return &HTTPPreOpenClient{
		baseURL: base,
		token:   strings.TrimSpace(token),
		client:  &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// Degrade 调用 core 的盘前降级入口。
func (c *HTTPPreOpenClient) Degrade(ctx context.Context, req PreOpenDegradeRequest) (PreOpenDegradeDecision, error) {
	payload, err := json.Marshal(struct {
		JobKind       string   `json:"job_kind"`
		TradingDay    string   `json:"trading_day"`
		TriggeredBy   string   `json:"triggered_by"`
		MissingInputs []string `json:"missing_inputs"`
	}{
		JobKind:       premarketJobKind,
		TradingDay:    req.TradingDay,
		TriggeredBy:   req.TriggeredBy,
		MissingInputs: req.MissingInputs,
	})
	if err != nil {
		return PreOpenDegradeDecision{}, fmt.Errorf("%w: encode request: %v", ErrPreOpenDegradeRejected, err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/api/risk/overnight_degrade", bytes.NewReader(payload))
	if err != nil {
		return PreOpenDegradeDecision{}, fmt.Errorf("%w: build request: %v", ErrPreOpenDegradeRejected, err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return PreOpenDegradeDecision{}, fmt.Errorf("%w: POST /api/risk/overnight_degrade: %v", ErrPreOpenDegradeUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return PreOpenDegradeDecision{}, fmt.Errorf("%w: read response: %v", ErrPreOpenDegradeUnavailable, err)
	}
	switch {
	case resp.StatusCode >= 500:
		return PreOpenDegradeDecision{}, fmt.Errorf("%w: POST /api/risk/overnight_degrade: %d %s",
			ErrPreOpenDegradeUnavailable, resp.StatusCode, preopenSnippet(body))
	case resp.StatusCode >= 400:
		return PreOpenDegradeDecision{}, fmt.Errorf("%w: POST /api/risk/overnight_degrade: %d %s",
			ErrPreOpenDegradeRejected, resp.StatusCode, preopenSnippet(body))
	}
	var decision PreOpenDegradeDecision
	if err := json.Unmarshal(body, &decision); err != nil {
		return PreOpenDegradeDecision{}, fmt.Errorf("%w: decode response: %v", ErrPreOpenDegradeRejected, err)
	}
	return decision, nil
}

// preopenSnippet 把上游错误体截成可读的一行。
func preopenSnippet(body []byte) string {
	const max = 240
	s := strings.TrimSpace(string(body))
	if len(s) > max {
		return s[:max] + "…"
	}
	return s
}
