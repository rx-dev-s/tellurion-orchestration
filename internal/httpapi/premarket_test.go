package httpapi

// ORCH-V32-P3-PREMARKET-READBACK 的判据（`go test ./internal/httpapi -run TestPremarket`）：
//   - 三态（healthy / degraded / failed）都能读回，degraded 附 core 决策；
//   - 空结果 ⇒ 404 `premarket_not_found`（没记过是事实，不是错误码伪装）；
//   - 鉴权：无凭证 401、角色不足 403、service 200；
//   - 幂等：调度器重放后仍只一行，两次读回 `evidence_id` 一致。

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-kit/auth"

	"tellurion-orchestration/internal/queue"
)

func newPremarketServer(t *testing.T) (*Server, *queue.MemoryEvidence, *auth.TokenService) {
	t.Helper()
	ev := queue.NewMemoryEvidence(nil)
	tokens := auth.NewTokenService(auth.Config{JWTSecret: []byte("premarket-readback-secret")})
	s := New(queue.NewMemory(), WithEvidence(ev), WithAuthorizer(NewAuthorizer(tokens)))
	return s, ev, tokens
}

func savePremarketEvidence(t *testing.T, ev *queue.MemoryEvidence, day, conclusion, reason string, extra map[string]any) *queue.EvidenceRecord {
	t.Helper()
	payload := map[string]any{
		"job_kind":     "preopen",
		"trading_day":  day,
		"triggered_at": "2026-12-17T01:10:00Z",
		"conclusion":   conclusion,
		"reason":       reason,
	}
	for k, v := range extra {
		payload[k] = v
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	rec, err := ev.SaveEvidence(context.Background(), &queue.EvidenceRecord{
		Kind:        queue.EvidenceKindPremarketJob,
		SubjectKind: queue.SubjectKindPremarketJob,
		SubjectID:   queue.PremarketJobID(day),
		Payload:     raw,
	})
	if err != nil {
		t.Fatalf("save evidence: %v", err)
	}
	return rec
}

func TestPremarketReadback_ThreeStates(t *testing.T) {
	const day = "2026-12-17"
	cases := []struct {
		name            string
		conclusion      string
		reason          string
		extra           map[string]any
		wantDegradation bool
	}{
		{
			name:       "healthy（数据齐备）",
			conclusion: queue.PreOpenConclusionHealthy,
			reason:     "data complete",
		},
		{
			name:       "degraded（已按 core 入口降级）",
			conclusion: queue.PreOpenConclusionDegraded,
			reason:     "conservative degrade applied from core entry",
			extra: map[string]any{
				"applied":                  true,
				"posture":                  "degrade",
				"cap_multiplier":           0.4,
				"threshold_set_version":    "tsv-1",
				"post_max_position_weight": 0.04,
			},
			wantDegradation: true,
		},
		{
			name:       "failed（判不了也降不了）",
			conclusion: queue.PreOpenConclusionFailed,
			reason:     "core degrade entry unavailable",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, ev, tokens := newPremarketServer(t)
			rec := savePremarketEvidence(t, ev, day, tc.conclusion, tc.reason, tc.extra)

			code, body := doAuth(t, s, http.MethodGet, "/api/runs/premarket/"+day, "", mustServiceToken(t, tokens))
			if code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body %s)", code, body)
			}
			var view premarketEvidenceView
			if err := json.Unmarshal([]byte(body), &view); err != nil {
				t.Fatalf("decode view: %v (%s)", err, body)
			}
			if view.TradingDay != day || view.JobID != queue.PremarketJobID(day) || view.JobKind != "preopen" {
				t.Fatalf("coordinates = %+v", view)
			}
			if view.Conclusion != tc.conclusion || view.Reason != tc.reason {
				t.Fatalf("conclusion/reason = %q/%q, want %q/%q",
					view.Conclusion, view.Reason, tc.conclusion, tc.reason)
			}
			if view.TriggeredAt != "2026-12-17T01:10:00Z" {
				t.Fatalf("triggered_at = %q", view.TriggeredAt)
			}
			if view.EvidenceID != rec.EvidenceID || view.PayloadHash != rec.PayloadHash {
				t.Fatalf("evidence identity = %q/%q, want %q/%q",
					view.EvidenceID, view.PayloadHash, rec.EvidenceID, rec.PayloadHash)
			}
			if tc.wantDegradation {
				if view.Degradation == nil {
					t.Fatal("degraded row must carry the core degrade decision")
				}
				if !view.Degradation.Applied || view.Degradation.Posture != "degrade" ||
					view.Degradation.CapMultiplier != 0.4 ||
					view.Degradation.ThresholdSetVersion != "tsv-1" ||
					view.Degradation.PostMaxPositionWeight != 0.04 {
					t.Fatalf("degradation = %+v", view.Degradation)
				}
			} else if view.Degradation != nil {
				t.Fatalf("%s must not carry degradation: %+v", tc.conclusion, view.Degradation)
			}
		})
	}
}

func TestPremarketReadback_Empty(t *testing.T) {
	s, _, tokens := newPremarketServer(t)
	code, body := doAuth(t, s, http.MethodGet, "/api/runs/premarket/2026-12-18", "", mustServiceToken(t, tokens))
	wantCode(t, code, body, http.StatusNotFound, "premarket_not_found")
}

func TestPremarketReadback_InvalidTradingDay(t *testing.T) {
	s, _, tokens := newPremarketServer(t)
	for _, day := range []string{"20261217", "2026-13-01", "today"} {
		code, body := doAuth(t, s, http.MethodGet, "/api/runs/premarket/"+day, "", mustServiceToken(t, tokens))
		wantCode(t, code, body, http.StatusBadRequest, "invalid_params")
	}
}

func TestPremarketReadback_Auth(t *testing.T) {
	s, ev, tokens := newPremarketServer(t)
	const day = "2026-12-17"
	savePremarketEvidence(t, ev, day, queue.PreOpenConclusionHealthy, "data complete", nil)
	path := "/api/runs/premarket/" + day

	code, body := doAuth(t, s, http.MethodGet, path, "", "")
	wantCode(t, code, body, http.StatusUnauthorized, "unauthenticated")

	code, body = doAuth(t, s, http.MethodGet, path, "", mustToken(t, tokens, "viewer"))
	wantCode(t, code, body, http.StatusForbidden, "forbidden")

	code, body = doAuth(t, s, http.MethodGet, path, "", mustServiceToken(t, tokens))
	if code != http.StatusOK {
		t.Fatalf("service read = %d, want 200 (body %s)", code, body)
	}
}

// premarketTestCalendar / premarketTestClient 只服务幂等用例：重放时调度器
// 必须在写第二行之前被证据存在性挡住（不重调 core）。
type premarketTestCalendar struct {
	days []time.Time
}

func (c premarketTestCalendar) TradingDays(context.Context, string, string) ([]time.Time, error) {
	return c.days, nil
}

type premarketTestClient struct {
	calls int
}

func (c *premarketTestClient) Degrade(context.Context, queue.PreOpenDegradeRequest) (queue.PreOpenDegradeDecision, error) {
	c.calls++
	return queue.PreOpenDegradeDecision{Applied: true}, nil
}

func TestPremarketReadback_IdempotentReplay(t *testing.T) {
	ctx := context.Background()
	day := "2026-12-17"
	ev := queue.NewMemoryEvidence(nil)
	client := &premarketTestClient{}
	scheduler, err := queue.NewPreOpenScheduler(
		premarketTestCalendar{days: []time.Time{time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)}},
		client,
		queue.StaticPreOpenProbe{}, // 数据齐备 ⇒ healthy，不调 core
		ev,
		queue.PreOpenOptions{
			Now:  func() time.Time { return time.Date(2026, 12, 17, 9, 10, 0, 0, time.UTC) },
			Zone: time.UTC,
		},
	)
	if err != nil {
		t.Fatalf("new scheduler: %v", err)
	}
	if created, err := scheduler.Tick(ctx); err != nil || !created {
		t.Fatalf("first tick = %v / %v, want created", created, err)
	}

	s := New(queue.NewMemory(), WithEvidence(ev), WithAuthorizer(NewOpenAuthorizer()))
	code, first := do(t, s, http.MethodGet, "/api/runs/premarket/"+day, "")
	if code != http.StatusOK {
		t.Fatalf("first read = %d (body %s)", code, first)
	}

	// 重放：同一交易日再 tick 一次必须跳过（证据已在账本里，跨重启同理）。
	if created, err := scheduler.Tick(ctx); err != nil || created {
		t.Fatalf("replay tick = %v / %v, want idempotent skip", created, err)
	}
	if client.calls != 0 {
		t.Fatalf("core degrade calls = %d, want 0 (complete data)", client.calls)
	}
	rows, err := ev.ListEvidenceBySubject(ctx, queue.SubjectKindPremarketJob, queue.PremarketJobID(day))
	if err != nil {
		t.Fatalf("list evidence: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("evidence rows = %d, want exactly 1", len(rows))
	}

	code, second := do(t, s, http.MethodGet, "/api/runs/premarket/"+day, "")
	if code != http.StatusOK {
		t.Fatalf("second read = %d (body %s)", code, second)
	}
	var a, b premarketEvidenceView
	if err := json.Unmarshal([]byte(first), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(second), &b); err != nil {
		t.Fatal(err)
	}
	if a.EvidenceID == "" || a.EvidenceID != b.EvidenceID {
		t.Fatalf("evidence_id changed across replay: %q -> %q", a.EvidenceID, b.EvidenceID)
	}
}
