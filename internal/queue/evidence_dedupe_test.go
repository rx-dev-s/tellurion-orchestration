package queue

// 证据幂等键唯一性的内存实现判据（ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX）：
// 与 PG 两条部分唯一索引同口径——actual_vs_expected / revalidation_trigger 同键
// 第二次写入被拒（ErrEvidenceIdempotencyConflict）；换键可写；其余 kind 仍只追加。

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/lifecycle"
)

func actualVsExpectedPayloadForTest(t *testing.T, definition, start, end, snapshotID string) json.RawMessage {
	t.Helper()
	payload := ActualVsExpectedEvidence{
		SnapshotID:     snapshotID,
		ContentHash:    strings.Repeat("b", 64),
		DefinitionHash: definition,
		PeriodStart:    start,
		PeriodEnd:      end,
		Coverage:       "incomplete",
		Dimensions: []ActualVsExpectedDimension{
			{Name: "exposure", Status: "absent"},
			{Name: "fills", Status: "absent"},
			{Name: "returns", Status: "absent"},
			{Name: "risk", Status: "absent"},
			{Name: "stability", Status: "absent"},
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal actual_vs_expected payload: %v", err)
	}
	return raw
}

func revalidationPayloadAt(t *testing.T, definition, observedAt string) json.RawMessage {
	t.Helper()
	trigger := revalidationTrigger(t, definition)
	trigger.ObservedAt = observedAt
	hash, err := trigger.ComputeHash()
	if err != nil {
		t.Fatalf("compute trigger hash: %v", err)
	}
	trigger.TriggerHash = hash
	raw, err := json.Marshal(trigger)
	if err != nil {
		t.Fatalf("marshal revalidation trigger: %v", err)
	}
	return raw
}

func TestEvidenceIdempotencyKeysRejectDuplicatesInMemory(t *testing.T) {
	clock := func() time.Time { return time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC) }
	store := NewMemoryEvidence(nil, MemoryOptions{Now: clock})
	const definition = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"

	// actual_vs_expected：同 (definition_hash, period_start, period_end) 第二次被拒。
	saveActual := func(snapshotID, start, end string) (*EvidenceRecord, error) {
		return store.SaveEvidence(t.Context(), &EvidenceRecord{
			Kind:        EvidenceKindActualVsExpected,
			SubjectKind: SubjectKindDefinition,
			SubjectID:   definition,
			Payload:     actualVsExpectedPayloadForTest(t, definition, start, end, snapshotID),
		})
	}
	if _, err := saveActual(strings.Repeat("1", 32), "2026-12-01", "2026-12-05"); err != nil {
		t.Fatalf("first actual_vs_expected save: %v", err)
	}
	_, err := saveActual(strings.Repeat("2", 32), "2026-12-01", "2026-12-05")
	if !errors.Is(err, ErrEvidenceIdempotencyConflict) {
		t.Fatalf("duplicate actual_vs_expected key err = %v, want ErrEvidenceIdempotencyConflict", err)
	}
	if _, err := saveActual(strings.Repeat("3", 32), "2026-12-01", "2026-12-06"); err != nil {
		t.Fatalf("different period must be accepted: %v", err)
	}

	// revalidation_trigger：同 (definition_hash, kind, source_ref, observed_at) 被拒。
	saveTrigger := func(observedAt string) (*EvidenceRecord, error) {
		return store.SaveEvidence(t.Context(), &EvidenceRecord{
			Kind:        EvidenceKindRevalidationTrigger,
			SubjectKind: SubjectKindDefinition,
			SubjectID:   definition,
			Payload:     revalidationPayloadAt(t, definition, observedAt),
		})
	}
	if _, err := saveTrigger("2026-12-16T09:00:00Z"); err != nil {
		t.Fatalf("first revalidation_trigger save: %v", err)
	}
	_, err = saveTrigger("2026-12-16T09:00:00Z")
	if !errors.Is(err, ErrEvidenceIdempotencyConflict) {
		t.Fatalf("duplicate revalidation_trigger key err = %v, want ErrEvidenceIdempotencyConflict", err)
	}
	if _, err := saveTrigger("2026-12-16T09:00:01Z"); err != nil {
		t.Fatalf("different observed_at must be accepted: %v", err)
	}

	// 无幂等键的审计流水 kind 仍可重复追加（部分唯一索引/内存判据都不得误伤）。
	replay := &EvidenceRecord{
		Kind:        EvidenceKindReplay,
		RunID:       "run-child",
		ParentRunID: "run-parent",
		Payload:     replayPayload("run-child"),
	}
	if _, err := store.SaveEvidence(t.Context(), replay); err != nil {
		t.Fatalf("first replay save: %v", err)
	}
	if _, err := store.SaveEvidence(t.Context(), replay); err != nil {
		t.Fatalf("append-only replay kind must still accept a second row: %v", err)
	}
}

func TestEvidenceKeyConflictOnlyForIdempotentKinds(t *testing.T) {
	const definition = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	a := &EvidenceRecord{
		Kind:    EvidenceKindRevalidationTrigger,
		Payload: revalidationPayloadAt(t, definition, "2026-12-16T09:00:00Z"),
	}
	b := &EvidenceRecord{
		Kind:        EvidenceKindRevalidationTrigger,
		SubjectKind: SubjectKindDefinition,
		SubjectID:   definition,
		Payload:     a.Payload,
	}
	if !EvidenceKeyConflict(a, b) {
		t.Fatal("same revalidation key must conflict")
	}
	c := &EvidenceRecord{
		Kind:    EvidenceKindRevalidationTrigger,
		Payload: revalidationPayloadAt(t, definition, "2026-12-16T09:00:01Z"),
	}
	if EvidenceKeyConflict(a, c) {
		t.Fatal("different observed_at must not conflict")
	}
	// 交叉 kind 不冲突（即使字段看起来相似）。
	d := &EvidenceRecord{
		Kind:    EvidenceKindActualVsExpected,
		Payload: json.RawMessage(`{"definition_hash":"` + definition + `","period_start":"2026-12-01","period_end":"2026-12-05"}`),
	}
	if EvidenceKeyConflict(a, d) {
		t.Fatal("different evidence kinds must not conflict")
	}
	// 触发 kind 的 TriggerHash 变了但幂等键没变：仍必须冲突（键不含 trigger_hash）。
	e := &EvidenceRecord{
		Kind:    EvidenceKindRevalidationTrigger,
		Payload: revalidationPayloadAt(t, definition, "2026-12-16T09:00:00Z"),
	}
	var obj map[string]any
	if err := json.Unmarshal(e.Payload, &obj); err != nil {
		t.Fatalf("decode trigger: %v", err)
	}
	obj["state"] = string(lifecycle.TriggerFired)
	raw, err := json.Marshal(obj)
	if err != nil {
		t.Fatalf("encode trigger: %v", err)
	}
	e.Payload = raw
	// 注意：直接改 state 不改 trigger_hash 会被 PrepareEvidence 拒；这里只用键判据，
	// 只要 definition_hash / kind / source_ref / observed_at 未变就必须判冲突。
	if !EvidenceKeyConflict(a, e) {
		t.Fatal("same idempotency key with a different trigger_hash must still conflict")
	}
}
