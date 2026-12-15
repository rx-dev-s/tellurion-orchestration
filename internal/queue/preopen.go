package queue

// 盘前固定时点作业（E-V32-2 / I-V32.P3，ORCH-V32-P3-PREMARKET-JOB）。
//
// 职责单一：每个交易日**开盘前固定时点**（时区 / 开盘时刻 / 提前量走配置）跑一次
// 盘前结论，并把结论写成一行 `run.run_evidence`（`kind=premarket_job`）。
//
// ─── 交易日 ────────────────────────────────────────────────────────
// 交易日由交易日历（data 仓 `GET /api/v1/trading/calendar`）决定：取「不早于今天
// 的第一个交易日」。日历不可用 ⇒ **作业失败并告警**，绝不猜日期（猜日期等于用
// 一个可能错误的交易日去锁保守上限）。
//
// ─── 幂等 ──────────────────────────────────────────────────────────
// 键 = `(job_kind=preopen, trading_day)`，落地为证据主体 id `preopen:<trading_day>`。
// 同一交易日已有证据 ⇒ 跳过（不重复调用 core、不写第二行），跨重启亦然（证据在
// `run.run_evidence`，不是进程内变量）。
//
// ─── 失败与保守降级 ────────────────────────────────────────────────
//   - 数据齐备（probe 报告无缺失）⇒ 结论 `healthy`，不调 core；
//   - 缺数据 / probe 失败 ⇒ 调 core 的盘前降级入口（`POST /api/risk/overnight_degrade`）
//     把 `conservative_default` 落成当日保守上限，结论 `degraded`；
//   - core 入口不可用 / 被拒 ⇒ **告警** + 结论 `failed`，绝不静默记成 healthy
//     （「没跑」不等于「正常」）。
//
// 本包不定义降级乘数或风控规则（归 core `pkg/risk`），只搬运与留痕。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
)

// 盘前作业的告警种类（复用技能告警通道 `SkillAlarm`，只是 failure_kind 不同）。
const (
	SkillFailurePreopenCalendar = "preopen_calendar_unavailable"
	SkillFailurePreopenDegrade  = "preopen_degrade_unavailable"
	SkillFailurePreopenEvidence = "preopen_evidence_not_stored"
)

// 盘前客户端 / 判据的哨兵错误。
var (
	// ErrPreOpenDegradeUnavailable 是 core 降级入口不可达 / 5xx。
	ErrPreOpenDegradeUnavailable = errors.New("queue: premarket degrade entry unavailable")
	// ErrPreOpenDegradeRejected 是 core 降级入口明确拒绝（4xx / 判不了）。
	ErrPreOpenDegradeRejected = errors.New("queue: premarket degrade entry rejected")
)

// PreOpenCalendar 是交易日历的读回门（`*research.HTTPCalendar` 满足）。
type PreOpenCalendar interface {
	TradingDays(ctx context.Context, startDate, endDate string) ([]time.Time, error)
}

// PreOpenProbe 报告当日盘前缺失的输入；空切片 = 数据齐备（不降级）。
//
// 真实的数据可用性探针尚未接线（🔶）——今天生产装配用 `StaticPreOpenProbe`
// （操作者显式声明当日缺失项），把它当作占位而不是「已探明数据齐全」。
type PreOpenProbe interface {
	MissingInputs(ctx context.Context, tradingDay time.Time) ([]string, error)
}

// StaticPreOpenProbe 是静态探针：原样返回预置的缺失项（测试 / 停机维护窗口用）。
type StaticPreOpenProbe struct {
	Missing []string
}

// MissingInputs 实现 PreOpenProbe。
func (p StaticPreOpenProbe) MissingInputs(context.Context, time.Time) ([]string, error) {
	return append([]string(nil), p.Missing...), nil
}

// PreOpenDegradeRequest 是调用 core 盘前降级入口的入参。
type PreOpenDegradeRequest struct {
	TradingDay    string
	TriggeredBy   string
	MissingInputs []string
}

// PreOpenDegradeDecision 是 core 返回的保守降级决策（本仓只搬运用得上的字段）。
type PreOpenDegradeDecision struct {
	Applied               bool    `json:"applied"`
	Posture               string  `json:"posture"`
	CapMultiplier         float64 `json:"cap_multiplier"`
	ThresholdSetVersion   string  `json:"threshold_set_version"`
	PostMaxPositionWeight float64 `json:"post_max_position_weight"`
	Replayed              bool    `json:"replayed"`
}

// PreOpenClient 是 core 盘前降级入口的客户端端口。
type PreOpenClient interface {
	Degrade(ctx context.Context, req PreOpenDegradeRequest) (PreOpenDegradeDecision, error)
}

// PreOpenOptions 是调度器的可注入项。
type PreOpenOptions struct {
	// Now 返回当前时间（默认 time.Now；测试固定时钟）。
	Now func() time.Time
	// Zone 是交易时区（默认 Asia/Shanghai）。
	Zone *time.Location
	// OpenTime 是开盘时刻 `HH:MM`（默认 09:30）。
	OpenTime string
	// BeforeOpen 是相对开盘的提前量（默认 30m）。
	BeforeOpen time.Duration
	// TriggeredBy 是写进审计的触发者（默认 "orchestration:preopen"）。
	TriggeredBy string
	// Alarm 是失败告警出口（nil = 只记日志）。
	Alarm SkillAlarm
}

// PreOpenScheduler 是盘前固定时点作业。
type PreOpenScheduler struct {
	calendar    PreOpenCalendar
	client      PreOpenClient
	probe       PreOpenProbe
	evidence    EvidenceStore
	now         func() time.Time
	zone        *time.Location
	openHour    int
	openMinute  int
	beforeOpen  time.Duration
	triggeredBy string
	alarm       SkillAlarm
}

// NewPreOpenScheduler 校验依赖与配置后构造调度器（任一不成立 ⇒ 启动失败）。
func NewPreOpenScheduler(calendar PreOpenCalendar, client PreOpenClient, probe PreOpenProbe, evidence EvidenceStore, opts PreOpenOptions) (*PreOpenScheduler, error) {
	if calendar == nil {
		return nil, fmt.Errorf("%w: preopen requires a trading calendar", ErrInvalidInput)
	}
	if client == nil {
		return nil, fmt.Errorf("%w: preopen requires a core degrade client", ErrInvalidInput)
	}
	if probe == nil {
		return nil, fmt.Errorf("%w: preopen requires a data-availability probe", ErrInvalidInput)
	}
	if evidence == nil {
		return nil, fmt.Errorf("%w: preopen requires an evidence store", ErrInvalidInput)
	}
	zone := opts.Zone
	if zone == nil {
		z, err := time.LoadLocation("Asia/Shanghai")
		if err != nil {
			return nil, fmt.Errorf("preopen: load zone Asia/Shanghai: %w", err)
		}
		zone = z
	}
	openTime := strings.TrimSpace(opts.OpenTime)
	if openTime == "" {
		openTime = "09:30"
	}
	hour, minute, err := parseClock(openTime)
	if err != nil {
		return nil, fmt.Errorf("preopen: open time %q: %w", openTime, err)
	}
	beforeOpen := opts.BeforeOpen
	if beforeOpen <= 0 {
		beforeOpen = 30 * time.Minute
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	triggeredBy := strings.TrimSpace(opts.TriggeredBy)
	if triggeredBy == "" {
		triggeredBy = "orchestration:preopen"
	}
	return &PreOpenScheduler{
		calendar:    calendar,
		client:      client,
		probe:       probe,
		evidence:    evidence,
		now:         now,
		zone:        zone,
		openHour:    hour,
		openMinute:  minute,
		beforeOpen:  beforeOpen,
		triggeredBy: triggeredBy,
		alarm:       opts.Alarm,
	}, nil
}

// Tick 检查是否到点并（幂等地）确保当日盘前结论已落账。
//
// 返回值 created=true 表示本次真的产出了新证据（推 / 测用）；幂等跳过返回 false。
// 「未到点」也返回 false、nil——那是正常的「还没到」，不是错误。
func (s *PreOpenScheduler) Tick(ctx context.Context) (bool, error) {
	now := s.now().In(s.zone)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.zone)

	days, err := s.calendar.TradingDays(ctx,
		today.Format("2006-01-02"),
		today.AddDate(0, 0, 14).Format("2006-01-02"))
	if err != nil {
		s.reportFailure(ctx, "", SkillFailurePreopenCalendar, err)
		return false, fmt.Errorf("preopen: trading calendar unavailable: %w", err)
	}
	tradingDay := firstDayOnOrAfter(days, today)
	if tradingDay.IsZero() {
		err := fmt.Errorf("preopen: calendar returned no trading day in the next 14 days")
		s.reportFailure(ctx, "", SkillFailurePreopenCalendar, err)
		return false, err
	}

	openAt := time.Date(tradingDay.Year(), tradingDay.Month(), tradingDay.Day(), s.openHour, s.openMinute, 0, 0, s.zone)
	preopenAt := openAt.Add(-s.beforeOpen)
	if now.Before(preopenAt) {
		// 还没到盘前时点：正常等待，不是错误、也不落证据。
		return false, nil
	}
	return s.ensure(ctx, tradingDay, now)
}

// ensure 幂等地产出某个交易日的盘前结论。
func (s *PreOpenScheduler) ensure(ctx context.Context, tradingDay, now time.Time) (bool, error) {
	day := tradingDay.Format("2006-01-02")
	jobID := PremarketJobID(day)

	existing, err := s.evidence.ListEvidenceBySubject(ctx, SubjectKindPremarketJob, jobID)
	if err != nil {
		s.reportFailure(ctx, jobID, SkillFailurePreopenEvidence, err)
		return false, fmt.Errorf("preopen: list existing evidence for %s: %w", day, err)
	}
	if len(existing) > 0 {
		// 当日结论已落账：幂等跳过（不重调 core、不写第二行）。
		return false, nil
	}

	missing, probeErr := s.probe.MissingInputs(ctx, tradingDay)
	if probeErr != nil {
		// 探针失败 = 判不了数据是否齐全 ⇒ 保守降级，不静默放行。
		missing = append(missing, "preopen_probe: "+probeErr.Error())
	}

	if len(missing) == 0 {
		// 数据齐备：不降级，结论 healthy。
		if err := s.saveEvidence(ctx, day, now, PreOpenConclusionHealthy, "data complete", nil); err != nil {
			return false, err
		}
		return true, nil
	}

	decision, derr := s.client.Degrade(ctx, PreOpenDegradeRequest{
		TradingDay:    day,
		TriggeredBy:   s.triggeredBy,
		MissingInputs: missing,
	})
	if derr != nil {
		// core 入口不可用 / 被拒：告警 + 结论 failed（failed 也留痕，没跑不是正常）。
		s.reportFailure(ctx, jobID, SkillFailurePreopenDegrade, derr)
		if evErr := s.saveEvidence(ctx, day, now, PreOpenConclusionFailed, derr.Error(), nil); evErr != nil {
			return false, evErr
		}
		return true, fmt.Errorf("preopen: %s: core degrade entry failed: %w", day, derr)
	}

	if err := s.saveEvidence(ctx, day, now, PreOpenConclusionDegraded,
		"conservative degrade applied from core entry", &decision); err != nil {
		return false, err
	}
	return true, nil
}

// saveEvidence 写一行 `kind=premarket_job` 的证据；写不进去 ⇒ 告警并上抛。
func (s *PreOpenScheduler) saveEvidence(ctx context.Context, day string, now time.Time, conclusion, reason string, decision *PreOpenDegradeDecision) error {
	payload := map[string]any{
		"job_kind":     premarketJobKind,
		"trading_day":  day,
		"triggered_at": now.UTC().Format(time.RFC3339),
		"conclusion":   conclusion,
		"reason":       reason,
	}
	if decision != nil {
		payload["applied"] = decision.Applied
		payload["posture"] = decision.Posture
		payload["cap_multiplier"] = decision.CapMultiplier
		payload["threshold_set_version"] = decision.ThresholdSetVersion
		payload["post_max_position_weight"] = decision.PostMaxPositionWeight
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		s.reportFailure(ctx, PremarketJobID(day), SkillFailurePreopenEvidence, err)
		return fmt.Errorf("preopen: encode evidence payload: %w", err)
	}
	rec := &EvidenceRecord{
		Kind:        EvidenceKindPremarketJob,
		SubjectKind: SubjectKindPremarketJob,
		SubjectID:   PremarketJobID(day),
		Payload:     raw,
	}
	if _, err := s.evidence.SaveEvidence(ctx, rec); err != nil {
		s.reportFailure(ctx, PremarketJobID(day), SkillFailurePreopenEvidence, err)
		return fmt.Errorf("preopen: save evidence for %s: %w", day, err)
	}
	log.Printf("preopen: %s conclusion=%s recorded (kind=%s)", day, conclusion, EvidenceKindPremarketJob)
	return nil
}

// reportFailure 把失败送告警出口（告警本身失败只记日志）。
func (s *PreOpenScheduler) reportFailure(ctx context.Context, jobID, code string, cause error) {
	log.Printf("preopen: alarm %s: %v", code, cause)
	if s.alarm == nil {
		return
	}
	if err := s.alarm.Alarm(ctx, SkillAlarmEvent{
		JobID:       jobID,
		SkillName:   premarketJobKind,
		FailureKind: code,
		Code:        code,
		Message:     cause.Error(),
		SubmittedBy: s.triggeredBy,
	}); err != nil {
		log.Printf("preopen: alarm %s delivery failed: %v", code, err)
	}
}

// Run 周期 Tick，直到 ctx 结束。
func (s *PreOpenScheduler) Run(ctx context.Context, every time.Duration) {
	if every <= 0 {
		every = time.Minute
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := s.Tick(ctx); err != nil && ctx.Err() == nil {
				log.Printf("preopen: %v", err)
			}
		}
	}
}

// parseClock 解析 `HH:MM`。
func parseClock(v string) (int, int, error) {
	parts := strings.SplitN(v, ":", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("want HH:MM")
	}
	var hour, minute int
	if _, err := fmt.Sscanf(parts[0], "%d", &hour); err != nil || hour < 0 || hour > 23 {
		return 0, 0, fmt.Errorf("hour out of range")
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &minute); err != nil || minute < 0 || minute > 59 {
		return 0, 0, fmt.Errorf("minute out of range")
	}
	return hour, minute, nil
}

// firstDayOnOrAfter 返回不早于 after（按日期粒度）的第一个交易日；没有则零值。
func firstDayOnOrAfter(days []time.Time, after time.Time) time.Time {
	a := time.Date(after.Year(), after.Month(), after.Day(), 0, 0, 0, 0, time.UTC)
	for _, d := range days {
		dd := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		if !dd.Before(a) {
			return d
		}
	}
	return time.Time{}
}
