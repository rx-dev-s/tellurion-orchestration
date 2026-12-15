package queue

// ORCH-V32-P3-PREMARKET-JOB 判据（`go test ./internal/queue -run TestPreOpenJob`）：
//   - 交易日由日历决定（不早于今天的第一个交易日）；
//   - 到点前不动作、到点后幂等地产出一行 `kind=premarket_job` 证据；
//   - 缺数据 ⇒ 调 core 降级入口、结论 degraded；
//   - 日历不可用 / core 入口不可用 ⇒ 告警，且 core 不可用时结论 failed（不是 healthy）；
//   - 同一交易日重复 tick 只产出一行（跨重启亦然：证据在账本，不是进程内变量）；
//   - 证据可读回（按主体 `premarket_job` + `preopen:<day>`）。

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

// ─── 测试替身 ──────────────────────────────────────────────────────

type fakeCalendar struct {
	days []time.Time
	err  error
}

func (c fakeCalendar) TradingDays(context.Context, string, string) ([]time.Time, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.days, nil
}

type fakePreOpenClient struct {
	decision PreOpenDegradeDecision
	err      error
	calls    int
	last     PreOpenDegradeRequest
}

func (c *fakePreOpenClient) Degrade(_ context.Context, req PreOpenDegradeRequest) (PreOpenDegradeDecision, error) {
	c.calls++
	c.last = req
	if c.err != nil {
		return PreOpenDegradeDecision{}, c.err
	}
	return c.decision, nil
}

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func newPreOpenSchedulerForTest(t *testing.T, cal PreOpenCalendar, client PreOpenClient, probe PreOpenProbe, ev EvidenceStore, now time.Time, alarm SkillAlarm) *PreOpenScheduler {
	t.Helper()
	s, err := NewPreOpenScheduler(cal, client, probe, ev, PreOpenOptions{
		Now:        func() time.Time { return now },
		Zone:       time.UTC,
		OpenTime:   "09:30",
		BeforeOpen: 30 * time.Minute,
		Alarm:      alarm,
	})
	if err != nil {
		t.Fatalf("new scheduler: %v", err)
	}
	return s
}

func premarketEvidence(t *testing.T, ev EvidenceStore, tradingDay string) []*EvidenceRecord {
	t.Helper()
	rows, err := ev.ListEvidenceBySubject(context.Background(), SubjectKindPremarketJob, PremarketJobID(tradingDay))
	if err != nil {
		t.Fatalf("list evidence: %v", err)
	}
	return rows
}

func conclusionOf(t *testing.T, rec *EvidenceRecord) string {
	t.Helper()
	var payload struct {
		Conclusion string `json:"conclusion"`
	}
	if err := json.Unmarshal(rec.Payload, &payload); err != nil {
		t.Fatalf("decode payload: %v (%s)", err, string(rec.Payload))
	}
	return payload.Conclusion
}

// ─── 用例 ──────────────────────────────────────────────────────────

func TestPreOpenJob(t *testing.T) {
	t.Run("数据齐备 ⇒ healthy，不调 core", func(t *testing.T) {
		ev := NewMemoryEvidence(nil)
		client := &fakePreOpenClient{}
		s := newPreOpenSchedulerForTest(t,
			fakeCalendar{days: []time.Time{day(2026, 12, 17)}},
			client, StaticPreOpenProbe{}, ev,
			time.Date(2026, 12, 17, 9, 10, 0, 0, time.UTC), nil)

		created, err := s.Tick(context.Background())
		if err != nil || !created {
			t.Fatalf("tick = %v / %v, want created", created, err)
		}
		if client.calls != 0 {
			t.Fatalf("core degrade calls = %d, want 0 for complete data", client.calls)
		}
		rows := premarketEvidence(t, ev, "2026-12-17")
		if len(rows) != 1 || conclusionOf(t, rows[0]) != PreOpenConclusionHealthy {
			t.Fatalf("evidence = %+v, want one healthy row", rows)
		}
	})

	t.Run("缺数据 ⇒ 调 core，结论 degraded", func(t *testing.T) {
		ev := NewMemoryEvidence(nil)
		client := &fakePreOpenClient{decision: PreOpenDegradeDecision{
			Applied: true, Posture: "halt", CapMultiplier: 0,
			ThresholdSetVersion: "tsv-1", PostMaxPositionWeight: 0,
		}}
		s := newPreOpenSchedulerForTest(t,
			fakeCalendar{days: []time.Time{day(2026, 12, 17)}},
			client, StaticPreOpenProbe{Missing: []string{"overnight_budget_snapshot"}}, ev,
			time.Date(2026, 12, 17, 9, 10, 0, 0, time.UTC), nil)

		created, err := s.Tick(context.Background())
		if err != nil || !created {
			t.Fatalf("tick = %v / %v", created, err)
		}
		if client.calls != 1 || client.last.TradingDay != "2026-12-17" {
			t.Fatalf("core degrade call = %+v (calls=%d)", client.last, client.calls)
		}
		if len(client.last.MissingInputs) != 1 || client.last.MissingInputs[0] != "overnight_budget_snapshot" {
			t.Fatalf("missing_inputs = %v", client.last.MissingInputs)
		}
		rows := premarketEvidence(t, ev, "2026-12-17")
		if len(rows) != 1 || conclusionOf(t, rows[0]) != PreOpenConclusionDegraded {
			t.Fatalf("evidence = %+v, want one degraded row", rows)
		}
	})

	t.Run("同一交易日重复 tick 幂等（不重调 core、不写第二行）", func(t *testing.T) {
		ev := NewMemoryEvidence(nil)
		client := &fakePreOpenClient{decision: PreOpenDegradeDecision{Applied: true, Posture: "degrade", CapMultiplier: 0.4, ThresholdSetVersion: "tsv-1", PostMaxPositionWeight: 0.04}}
		cal := fakeCalendar{days: []time.Time{day(2026, 12, 17)}}
		s := newPreOpenSchedulerForTest(t, cal, client, StaticPreOpenProbe{Missing: []string{"x"}}, ev,
			time.Date(2026, 12, 17, 9, 10, 0, 0, time.UTC), nil)

		if _, err := s.Tick(context.Background()); err != nil {
			t.Fatalf("first tick: %v", err)
		}
		created, err := s.Tick(context.Background())
		if err != nil || created {
			t.Fatalf("second tick = %v / %v, want not created", created, err)
		}
		if client.calls != 1 {
			t.Fatalf("core degrade calls = %d, want 1 (replay must not re-call)", client.calls)
		}
		if rows := premarketEvidence(t, ev, "2026-12-17"); len(rows) != 1 {
			t.Fatalf("evidence rows = %d, want exactly 1", len(rows))
		}
	})

	t.Run("日历不可用 ⇒ 失败并告警（不猜日期）", func(t *testing.T) {
		alarm := &recordingAlarm{}
		ev := NewMemoryEvidence(nil)
		s := newPreOpenSchedulerForTest(t, fakeCalendar{err: errors.New("calendar down")},
			&fakePreOpenClient{}, StaticPreOpenProbe{}, ev,
			time.Date(2026, 12, 17, 9, 10, 0, 0, time.UTC), alarm)

		created, err := s.Tick(context.Background())
		if err == nil || created {
			t.Fatalf("tick = %v / %v, want failure", created, err)
		}
		if len(alarm.events) != 1 || alarm.events[0].FailureKind != SkillFailurePreopenCalendar {
			t.Fatalf("alarms = %+v, want one %s", alarm.events, SkillFailurePreopenCalendar)
		}
	})

	t.Run("core 入口不可用 ⇒ 告警 + 结论 failed（不得静默放行）", func(t *testing.T) {
		alarm := &recordingAlarm{}
		ev := NewMemoryEvidence(nil)
		client := &fakePreOpenClient{err: ErrPreOpenDegradeUnavailable}
		s := newPreOpenSchedulerForTest(t, fakeCalendar{days: []time.Time{day(2026, 12, 17)}},
			client, StaticPreOpenProbe{Missing: []string{"snapshot"}}, ev,
			time.Date(2026, 12, 17, 9, 10, 0, 0, time.UTC), alarm)

		_, err := s.Tick(context.Background())
		if err == nil {
			t.Fatal("tick must return an error when the degrade entry is unavailable")
		}
		if len(alarm.events) != 1 || alarm.events[0].FailureKind != SkillFailurePreopenDegrade {
			t.Fatalf("alarms = %+v, want one %s", alarm.events, SkillFailurePreopenDegrade)
		}
		rows := premarketEvidence(t, ev, "2026-12-17")
		if len(rows) != 1 || conclusionOf(t, rows[0]) != PreOpenConclusionFailed {
			t.Fatalf("evidence = %+v, want one failed row (not healthy)", rows)
		}
	})

	t.Run("未到盘前时点 ⇒ 不动作", func(t *testing.T) {
		ev := NewMemoryEvidence(nil)
		client := &fakePreOpenClient{}
		s := newPreOpenSchedulerForTest(t, fakeCalendar{days: []time.Time{day(2026, 12, 17)}},
			client, StaticPreOpenProbe{Missing: []string{"snapshot"}}, ev,
			time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC), nil)

		created, err := s.Tick(context.Background())
		if err != nil || created {
			t.Fatalf("tick = %v / %v, want idle", created, err)
		}
		if client.calls != 0 {
			t.Fatalf("core calls = %d, want 0 before preopen", client.calls)
		}
		if rows := premarketEvidence(t, ev, "2026-12-17"); len(rows) != 0 {
			t.Fatalf("evidence written before preopen: %+v", rows)
		}
	})

	t.Run("非交易日 => 解析到下一个交易日，未到点不动作", func(t *testing.T) {
		ev := NewMemoryEvidence(nil)
		client := &fakePreOpenClient{}
		// 周六：日历只给下周一。
		s := newPreOpenSchedulerForTest(t, fakeCalendar{days: []time.Time{day(2026, 12, 21)}},
			client, StaticPreOpenProbe{Missing: []string{"snapshot"}}, ev,
			time.Date(2026, 12, 19, 9, 10, 0, 0, time.UTC), nil)

		created, err := s.Tick(context.Background())
		if err != nil || created {
			t.Fatalf("tick on non-trading day = %v / %v, want idle", created, err)
		}
		if rows := premarketEvidence(t, ev, "2026-12-21"); len(rows) != 0 {
			t.Fatalf("must not produce Monday evidence on Saturday: %+v", rows)
		}
	})

	t.Run("装配期 fail-closed：缺依赖即拒绝构造", func(t *testing.T) {
		ev := NewMemoryEvidence(nil)
		if _, err := NewPreOpenScheduler(nil, &fakePreOpenClient{}, StaticPreOpenProbe{}, ev, PreOpenOptions{}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("nil calendar err = %v, want ErrInvalidInput", err)
		}
		if _, err := NewPreOpenScheduler(fakeCalendar{}, nil, StaticPreOpenProbe{}, ev, PreOpenOptions{}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("nil client err = %v, want ErrInvalidInput", err)
		}
		if _, err := NewPreOpenScheduler(fakeCalendar{}, &fakePreOpenClient{}, nil, ev, PreOpenOptions{}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("nil probe err = %v, want ErrInvalidInput", err)
		}
		if _, err := NewPreOpenScheduler(fakeCalendar{}, &fakePreOpenClient{}, StaticPreOpenProbe{}, nil, PreOpenOptions{}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("nil evidence err = %v, want ErrInvalidInput", err)
		}
		if _, err := NewPreOpenScheduler(fakeCalendar{}, &fakePreOpenClient{}, StaticPreOpenProbe{}, ev,
			PreOpenOptions{OpenTime: "25:99"}); err == nil {
			t.Fatal("bad open time must be rejected")
		}
	})
}
