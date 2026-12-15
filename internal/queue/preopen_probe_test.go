package queue

// ORCH-V32-P3-PREMARKET-JOB 真探针的判据（`go test ./internal/queue -run TestHTTPPreOpenProbe`）：
//   - 数据齐备 ⇒ 空缺失项（作业据此 healthy、不调 core）；
//   - 日历 / 批量行情不可用（非 2xx）⇒ ErrPreOpenProbeUnavailable；
//   - 超时 ⇒ ErrPreOpenProbeUnavailable（不把「读不到」当「齐备」）；
//   - 部分缺 ⇒ 逐票点名（error / no_data / stale / no_result），不影响其它票；
//   - 交易日不在日历 ⇒ trading_calendar:<day>；
//   - 请求 wire 形状（路径 / 方法 / 批量查询参数）与 data 的契约一致；
//   - 装配期 fail-closed：非法 baseURL / 空标的一律拒绝构造。

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func mustProbe(t *testing.T, baseURL string, opts PreOpenProbeOptions) *HTTPPreOpenProbe {
	t.Helper()
	p, err := NewHTTPPreOpenProbe(baseURL, "data-token", opts)
	if err != nil {
		t.Fatalf("new probe: %v", err)
	}
	return p
}

func writeJSONBody(t *testing.T, w http.ResponseWriter, status int, body any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("encode: %v", err)
	}
}

func TestHTTPPreOpenProbe(t *testing.T) {
	tradingDay := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	ctx := context.Background()

	t.Run("数据齐备 ⇒ 空缺失项，且请求形状符合 data 契约", func(t *testing.T) {
		var gotBulk bulkOHLCVRequest
		var gotCalendarStart, gotCalendarEnd string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/v1/trading/calendar":
				if r.Method != http.MethodGet {
					t.Errorf("calendar method = %s, want GET", r.Method)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer data-token" {
					t.Errorf("Authorization = %q, want Bearer data-token", got)
				}
				gotCalendarStart = r.URL.Query().Get("start")
				gotCalendarEnd = r.URL.Query().Get("end")
				writeJSONBody(t, w, http.StatusOK, map[string]any{
					"trading_days": []string{"2026-12-15", "2026-12-16", "2026-12-17"},
				})
			case "/api/v1/ohlcv/bulk":
				if r.Method != http.MethodPost {
					t.Errorf("bulk method = %s, want POST", r.Method)
				}
				if err := json.NewDecoder(r.Body).Decode(&gotBulk); err != nil {
					t.Errorf("decode bulk body: %v", err)
				}
				writeJSONBody(t, w, http.StatusOK, map[string]any{
					"results": []any{
						map[string]any{
							"symbol": "600519.SH",
							"ohlcv":  []any{map[string]any{"date": "2026-12-16T00:00:00Z"}},
						},
					},
				})
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		p := mustProbe(t, srv.URL, PreOpenProbeOptions{Symbols: []string{"600519.SH"}})
		missing, err := p.MissingInputs(ctx, tradingDay)
		if err != nil || len(missing) != 0 {
			t.Fatalf("missing = %v / err = %v, want none", missing, err)
		}
		if gotCalendarStart != "2026-12-07" || gotCalendarEnd != "2026-12-17" {
			t.Fatalf("calendar window = %s..%s, want 2026-12-07..2026-12-17",
				gotCalendarStart, gotCalendarEnd)
		}
		wantBulk := bulkOHLCVRequest{
			Symbols:   []string{"600519.SH"},
			StartDate: "20261207",
			EndDate:   "20261217",
		}
		if !reflect.DeepEqual(gotBulk, wantBulk) {
			t.Fatalf("bulk body = %+v, want %+v", gotBulk, wantBulk)
		}
	})

	t.Run("日历不可用 ⇒ ErrPreOpenProbeUnavailable", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSONBody(t, w, http.StatusServiceUnavailable, map[string]any{"error": "calendar down"})
		}))
		defer srv.Close()

		p := mustProbe(t, srv.URL, PreOpenProbeOptions{Symbols: []string{"600519.SH"}})
		if _, err := p.MissingInputs(ctx, tradingDay); !errors.Is(err, ErrPreOpenProbeUnavailable) {
			t.Fatalf("err = %v, want ErrPreOpenProbeUnavailable", err)
		}
	})

	t.Run("批量行情不可用 ⇒ ErrPreOpenProbeUnavailable", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v1/trading/calendar" {
				writeJSONBody(t, w, http.StatusOK, map[string]any{
					"trading_days": []string{"2026-12-16", "2026-12-17"},
				})
				return
			}
			writeJSONBody(t, w, http.StatusInternalServerError, map[string]any{"error": "ohlcv down"})
		}))
		defer srv.Close()

		p := mustProbe(t, srv.URL, PreOpenProbeOptions{Symbols: []string{"600519.SH"}})
		if _, err := p.MissingInputs(ctx, tradingDay); !errors.Is(err, ErrPreOpenProbeUnavailable) {
			t.Fatalf("err = %v, want ErrPreOpenProbeUnavailable", err)
		}
	})

	t.Run("超时 ⇒ ErrPreOpenProbeUnavailable", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(300 * time.Millisecond)
			writeJSONBody(t, w, http.StatusOK, map[string]any{"trading_days": []string{"2026-12-17"}})
		}))
		defer srv.Close()

		p := mustProbe(t, srv.URL, PreOpenProbeOptions{
			Symbols: []string{"600519.SH"},
			Timeout: 50 * time.Millisecond,
		})
		if _, err := p.MissingInputs(ctx, tradingDay); !errors.Is(err, ErrPreOpenProbeUnavailable) {
			t.Fatalf("err = %v, want ErrPreOpenProbeUnavailable (timeout must not read as complete)", err)
		}
	})

	t.Run("部分缺 ⇒ 逐票点名，其它票不受影响", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v1/trading/calendar" {
				writeJSONBody(t, w, http.StatusOK, map[string]any{
					"trading_days": []string{"2026-12-15", "2026-12-16", "2026-12-17"},
				})
				return
			}
			writeJSONBody(t, w, http.StatusOK, map[string]any{
				"results": []any{
					map[string]any{
						"symbol": "A.SH",
						"ohlcv":  []any{map[string]any{"date": "2026-12-16T00:00:00Z"}},
					},
					map[string]any{"symbol": "B.SH", "ohlcv": []any{}, "error": "symbol not found"},
					map[string]any{"symbol": "C.SH", "ohlcv": []any{}},
					map[string]any{
						"symbol": "D.SH",
						"ohlcv":  []any{map[string]any{"date": "2026-12-15T00:00:00Z"}},
					},
					// E.SH 不在 results 里（缺结果）。
				},
			})
		}))
		defer srv.Close()

		p := mustProbe(t, srv.URL, PreOpenProbeOptions{Symbols: []string{"A.SH", "B.SH", "C.SH", "D.SH", "E.SH"}})
		missing, err := p.MissingInputs(ctx, tradingDay)
		if err != nil {
			t.Fatalf("MissingInputs: %v", err)
		}
		want := []string{
			"ohlcv:B.SH:error",
			"ohlcv:C.SH:no_data",
			"ohlcv:D.SH:stale",
			"ohlcv:E.SH:no_result",
		}
		if !reflect.DeepEqual(missing, want) {
			t.Fatalf("missing = %v, want %v", missing, want)
		}
	})

	t.Run("交易日不在日历 ⇒ trading_calendar:<day>", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v1/trading/calendar" {
				writeJSONBody(t, w, http.StatusOK, map[string]any{
					"trading_days": []string{"2026-12-15", "2026-12-16"},
				})
				return
			}
			writeJSONBody(t, w, http.StatusOK, map[string]any{
				"results": []any{
					map[string]any{
						"symbol": "600519.SH",
						"ohlcv":  []any{map[string]any{"date": "2026-12-16T00:00:00Z"}},
					},
				},
			})
		}))
		defer srv.Close()

		p := mustProbe(t, srv.URL, PreOpenProbeOptions{Symbols: []string{"600519.SH"}})
		missing, err := p.MissingInputs(ctx, tradingDay)
		if err != nil {
			t.Fatalf("MissingInputs: %v", err)
		}
		want := []string{"trading_calendar:2026-12-17"}
		if !reflect.DeepEqual(missing, want) {
			t.Fatalf("missing = %v, want %v", missing, want)
		}
	})

	t.Run("空日历 ⇒ ErrPreOpenProbeUnavailable（不猜交易日）", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSONBody(t, w, http.StatusOK, map[string]any{"trading_days": []any{}})
		}))
		defer srv.Close()

		p := mustProbe(t, srv.URL, PreOpenProbeOptions{Symbols: []string{"600519.SH"}})
		if _, err := p.MissingInputs(ctx, tradingDay); !errors.Is(err, ErrPreOpenProbeUnavailable) {
			t.Fatalf("err = %v, want ErrPreOpenProbeUnavailable", err)
		}
	})

	t.Run("装配期 fail-closed", func(t *testing.T) {
		if _, err := NewHTTPPreOpenProbe("localhost:18081", "", PreOpenProbeOptions{Symbols: []string{"x"}}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("invalid base url err = %v, want ErrInvalidInput", err)
		}
		if _, err := NewHTTPPreOpenProbe("http://127.0.0.1:18081", "", PreOpenProbeOptions{Symbols: []string{" ", ""}}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("empty symbols err = %v, want ErrInvalidInput", err)
		}
		p, err := NewHTTPPreOpenProbe("http://127.0.0.1:18081/", "", PreOpenProbeOptions{
			Symbols: []string{" A.SH ", "A.SH", "B.SH"},
		})
		if err != nil {
			t.Fatalf("valid probe: %v", err)
		}
		if want := []string{"A.SH", "B.SH"}; !reflect.DeepEqual(p.symbols, want) {
			t.Fatalf("symbols = %v, want %v (trim + dedupe, order kept)", p.symbols, want)
		}
	})
}
