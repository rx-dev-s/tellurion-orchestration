package httpapi

// `GET /api/runs/{id}/evidence`：证据坐标的只读面（P1a② / P1c③）。
//
// 证据是**只追加的审计流水**（同一 run 可以有多条：重放两次、相关性复核两次），
// 所以读面回 `{run_id, evidence:[…]}` 而不是单条——压成一条等于让调用方以为
// 「只有最后一次」。`response` 是上游原文（`json.RawMessage`），
// `response_hash = sha256(原文)`，调用方据此验证拿到的是同一份字节。

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"tellurion-orchestration/internal/queue"
	"tellurion-orchestration/internal/research"
)

// evidenceView 是一条证据的 wire 形状。`payload` / `response` 原样透出：
// 本层不改写坐标，也不重编码上游原文（`json.RawMessage` 只做紧凑化）。
type evidenceView struct {
	EvidenceID string `json:"evidence_id"`
	Kind       string `json:"kind"`
	// SubjectKind / SubjectID 是主体坐标（run 或 skill_job）。主体是 run 时
	// `run_id` 同时给出；技能证据没有 run_id，故它 omitempty。
	SubjectKind  string          `json:"subject_kind,omitempty"`
	SubjectID    string          `json:"subject_id,omitempty"`
	RunID        string          `json:"run_id,omitempty"`
	ParentRunID  string          `json:"parent_run_id,omitempty"`
	Payload      json.RawMessage `json:"payload"`
	PayloadHash  string          `json:"payload_hash"`
	Response     json.RawMessage `json:"response,omitempty"`
	ResponseHash string          `json:"response_hash,omitempty"`
	CreatedAt    *time.Time      `json:"created_at"`
}

// evidenceListBody 是读面的响应体。
type evidenceListBody struct {
	RunID    string         `json:"run_id"`
	Evidence []evidenceView `json:"evidence"`
	// Registration 是 M0 出口 #4 的 registration 标记（additive）。
	Registration research.Registration `json:"registration"`
}

func evidenceViewOf(rec *queue.EvidenceRecord) evidenceView {
	return evidenceView{
		EvidenceID:   rec.EvidenceID,
		Kind:         string(rec.Kind),
		SubjectKind:  rec.SubjectKind,
		SubjectID:    rec.SubjectID,
		RunID:        rec.RunID,
		ParentRunID:  rec.ParentRunID,
		Payload:      rec.Payload,
		PayloadHash:  rec.PayloadHash,
		Response:     rec.Response,
		ResponseHash: rec.ResponseHash,
		CreatedAt:    timePtr(rec.CreatedAt),
	}
}

// serveEvidence 见 docs/api-schema.md §1「证据坐标」。
//
// 先 `q.Get` 再列证据：未知 run → 404 `job_not_found`（与其它 run 子资源同语义），
// 已知 run 但没证据 → 200 空数组（「没记过」是一个可观测事实，不是错误）。
func (s *Server) serveEvidence(w http.ResponseWriter, r *http.Request, runID string) {
	job, err := s.q.Get(r.Context(), runID)
	if err != nil {
		writeError(w, err)
		return
	}
	rows, err := s.evidence.ListEvidence(r.Context(), runID)
	if err != nil {
		writeError(w, err)
		return
	}
	views := make([]evidenceView, 0, len(rows))
	for _, rec := range rows {
		views = append(views, evidenceViewOf(rec))
	}
	writeJSON(w, http.StatusOK, evidenceListBody{
		RunID:        runID,
		Evidence:     views,
		Registration: s.registrationOf(r.Context(), job.ID, job.ParentJobID),
	})
}

// evidenceAttemptView 是一条失败尝试的 wire 形状（`GET …/evidence-attempts`）。
//
// 它**不是证据**：没有上游原文（`payload` 是我们发出去的调用坐标），只回答
// 「这次校验发过、但没拿到可用原文」。门禁侧的三态判定：
// 证据非空 = 做过且有原文；尝试非空 = 做过但失败；两者皆空 = 没做。
type evidenceAttemptView struct {
	AttemptID      string          `json:"attempt_id"`
	Kind           string          `json:"kind"`
	RunID          string          `json:"run_id"`
	Status         string          `json:"status"`
	ErrorCode      string          `json:"error_code"`
	UpstreamStatus int             `json:"upstream_status,omitempty"`
	UpstreamCode   string          `json:"upstream_code,omitempty"`
	Payload        json.RawMessage `json:"payload"`
	PayloadHash    string          `json:"payload_hash"`
	CreatedAt      *time.Time      `json:"created_at"`
}

// evidenceAttemptListBody 是失败尝试读面的响应体。
type evidenceAttemptListBody struct {
	RunID    string                `json:"run_id"`
	Attempts []evidenceAttemptView `json:"attempts"`
	// Registration 是 M0 出口 #4 的 registration 标记（additive）。
	Registration research.Registration `json:"registration"`
}

func evidenceAttemptViewOf(rec *queue.EvidenceAttempt) evidenceAttemptView {
	return evidenceAttemptView{
		AttemptID:      rec.AttemptID,
		Kind:           string(rec.Kind),
		RunID:          rec.RunID,
		Status:         string(rec.Status),
		ErrorCode:      rec.ErrorCode,
		UpstreamStatus: rec.UpstreamStatus,
		UpstreamCode:   rec.UpstreamCode,
		Payload:        rec.Payload,
		PayloadHash:    rec.PayloadHash,
		CreatedAt:      timePtr(rec.CreatedAt),
	}
}

// serveEvidenceAttempts 见 docs/api-schema.md §1「证据坐标」。
//
// 与 serveEvidence 同形：未知 run → 404，没失败过 → 200 空数组。
func (s *Server) serveEvidenceAttempts(w http.ResponseWriter, r *http.Request, runID string) {
	job, err := s.q.Get(r.Context(), runID)
	if err != nil {
		writeError(w, err)
		return
	}
	rows, err := s.evidence.ListAttempts(r.Context(), runID)
	if err != nil {
		writeError(w, err)
		return
	}
	views := make([]evidenceAttemptView, 0, len(rows))
	for _, rec := range rows {
		views = append(views, evidenceAttemptViewOf(rec))
	}
	writeJSON(w, http.StatusOK, evidenceAttemptListBody{
		RunID:        runID,
		Attempts:     views,
		Registration: s.registrationOf(r.Context(), job.ID, job.ParentJobID),
	})
}

// premarketEvidencePayload 是 `kind=premarket_job` 载荷里读回面用到的字段
// （形状唯一真相仍是 `queue.validatePremarketJobPayload`，本结构只解码、不复刻校验）。
type premarketEvidencePayload struct {
	JobKind               string  `json:"job_kind"`
	TradingDay            string  `json:"trading_day"`
	TriggeredAt           string  `json:"triggered_at"`
	Conclusion            string  `json:"conclusion"`
	Reason                string  `json:"reason"`
	Applied               bool    `json:"applied"`
	Posture               string  `json:"posture"`
	CapMultiplier         float64 `json:"cap_multiplier"`
	ThresholdSetVersion   string  `json:"threshold_set_version"`
	PostMaxPositionWeight float64 `json:"post_max_position_weight"`
}

// premarketDegradationView 是 degraded 结论附带的 core 保守降级决策。
type premarketDegradationView struct {
	Applied               bool    `json:"applied"`
	Posture               string  `json:"posture"`
	CapMultiplier         float64 `json:"cap_multiplier"`
	ThresholdSetVersion   string  `json:"threshold_set_version"`
	PostMaxPositionWeight float64 `json:"post_max_position_weight"`
}

// premarketEvidenceView 是 `GET /api/runs/premarket/{trading_day}` 的响应体。
//
// 三态沿用写入侧词表（healthy / degraded / failed），不另造一套「正常 / 异常」：
// 读回面若把 failed 折成「无数据」，运维会以为作业没跑过。
type premarketEvidenceView struct {
	TradingDay  string                    `json:"trading_day"`
	JobID       string                    `json:"job_id"`
	JobKind     string                    `json:"job_kind"`
	Conclusion  string                    `json:"conclusion"`
	TriggeredAt string                    `json:"triggered_at"`
	Reason      string                    `json:"reason"`
	EvidenceID  string                    `json:"evidence_id"`
	PayloadHash string                    `json:"payload_hash"`
	RecordedAt  *time.Time                `json:"recorded_at"`
	Degradation *premarketDegradationView `json:"degradation,omitempty"`
}

// servePremarketEvidence 见 docs/api-schema.md §1「盘前作业（V32 P3）」与 §2：
// 按 `trading_day` 读 `run.run_evidence` 里 `kind=premarket_job` 的那一行。
//
// 复用 `EvidenceStore.ListEvidenceBySubject`（主体 `premarket_job` + 幂等键
// `preopen:<day>`），不新造存储；未知交易日 ⇒ 404 `premarket_not_found`
// （「没记过」是事实，不与三态结论混为一谈）。
func (s *Server) servePremarketEvidence(w http.ResponseWriter, r *http.Request) {
	day := strings.TrimSpace(r.PathValue("trading_day"))
	if _, err := time.Parse("2006-01-02", day); err != nil {
		writeInvalidParams(w, fmt.Errorf("trading_day must be YYYY-MM-DD, got %q", day))
		return
	}
	jobID := queue.PremarketJobID(day)
	rows, err := s.evidence.ListEvidenceBySubject(r.Context(), queue.SubjectKindPremarketJob, jobID)
	if err != nil {
		writeError(w, err)
		return
	}
	if len(rows) == 0 {
		writeJSON(w, http.StatusNotFound, errorBody{
			Error: "no premarket evidence recorded for " + day,
			Code:  "premarket_not_found",
		})
		return
	}
	// 幂等契约保证同一交易日只有一行；若真出现多行（外部直写 / 迁移残留），
	// 读最新一行而不是把两条结论折成一条——覆盖会抹掉先前的审计事实。
	rec := rows[len(rows)-1]
	var payload premarketEvidencePayload
	if err := json.Unmarshal(rec.Payload, &payload); err != nil {
		writePremarketUnreadable(w, day, err)
		return
	}
	if payload.TradingDay != day || payload.JobKind != "preopen" {
		writePremarketUnreadable(w, day, fmt.Errorf(
			"payload coordinates (job_kind=%q, trading_day=%q) do not match the requested day",
			payload.JobKind, payload.TradingDay))
		return
	}
	switch payload.Conclusion {
	case queue.PreOpenConclusionHealthy, queue.PreOpenConclusionDegraded, queue.PreOpenConclusionFailed:
	default:
		writePremarketUnreadable(w, day, fmt.Errorf("unknown conclusion %q", payload.Conclusion))
		return
	}
	view := premarketEvidenceView{
		TradingDay:  payload.TradingDay,
		JobID:       jobID,
		JobKind:     payload.JobKind,
		Conclusion:  payload.Conclusion,
		TriggeredAt: payload.TriggeredAt,
		Reason:      payload.Reason,
		EvidenceID:  rec.EvidenceID,
		PayloadHash: rec.PayloadHash,
		RecordedAt:  timePtr(rec.CreatedAt),
	}
	if payload.Conclusion == queue.PreOpenConclusionDegraded {
		view.Degradation = &premarketDegradationView{
			Applied:               payload.Applied,
			Posture:               payload.Posture,
			CapMultiplier:         payload.CapMultiplier,
			ThresholdSetVersion:   payload.ThresholdSetVersion,
			PostMaxPositionWeight: payload.PostMaxPositionWeight,
		}
	}
	writeJSON(w, http.StatusOK, view)
}

// writePremarketUnreadable 是「行在、但读不出来」的 500：账本里的行坏了，
// 不得猜它大概说了什么（与 monitor / revalidation 的 unreadable 同一条纪律）。
func writePremarketUnreadable(w http.ResponseWriter, day string, err error) {
	log.Printf("httpapi: premarket evidence for %s is unreadable: %v", day, err)
	writeJSON(w, http.StatusInternalServerError, errorBody{
		Error: "premarket evidence payload is unreadable",
		Code:  "premarket_evidence_unreadable",
	})
}
