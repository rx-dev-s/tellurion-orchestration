package pgstore_test

// 证据幂等键唯一索引的 PG 腿（ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX）：
//   - `actual_vs_expected` / `revalidation_trigger` 同键第二次写被库侧唯一索引拒
//     （错误归一到 queue.ErrEvidenceIdempotencyConflict，不误报成重复 evidence_id）；
//   - 换任一键字段可写，且其他 kind（审计流水）不受影响；
//   - 并发首写：两个首次请求都查到空，仍只落一行 / 八条各一行，输方回读既有行折成
//     幂等返回（服务层冲突回读路径）。
//
// ORCHESTRATION_TEST_DSN 未设则 skip（台账如实记「未执行」，不用假 PASS 顶替）。

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/lifecycle"

	"tellurion-orchestration/internal/monitor"
	"tellurion-orchestration/internal/queue"
	"tellurion-orchestration/internal/revalidation"
)

func pgActualVsExpectedEvidencePayload(t *testing.T, definition, start, end, snapshotID string) json.RawMessage {
	t.Helper()
	payload := queue.ActualVsExpectedEvidence{
		SnapshotID:     snapshotID,
		ContentHash:    strings.Repeat("9", 64),
		DefinitionHash: definition,
		PeriodStart:    start,
		PeriodEnd:      end,
		Coverage:       "incomplete",
		Dimensions: []queue.ActualVsExpectedDimension{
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

func pgTriggerEvidencePayload(t *testing.T, definition, kind, sourceRef, observedAt, triggerID string) json.RawMessage {
	t.Helper()
	trigger := lifecycle.Trigger{
		TriggerID:      triggerID,
		DefinitionHash: definition,
		Kind:           lifecycle.TriggerKind(kind),
		State:          lifecycle.TriggerNotFired,
		SourceRef:      sourceRef,
		ObservedAt:     observedAt,
	}
	hash, err := trigger.ComputeHash()
	if err != nil {
		t.Fatalf("compute trigger hash: %v", err)
	}
	trigger.TriggerHash = hash
	raw, err := json.Marshal(trigger)
	if err != nil {
		t.Fatalf("marshal trigger: %v", err)
	}
	return raw
}

func TestPGEvidence_UniqueIndexRejectsDuplicateActualVsExpectedKey(t *testing.T) {
	store := newStore(t)
	ctx := t.Context()
	ev := store.Evidence()
	const definition = "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"

	save := func(def, start, end, snapshotID string) (*queue.EvidenceRecord, error) {
		return ev.SaveEvidence(ctx, &queue.EvidenceRecord{
			Kind:        queue.EvidenceKindActualVsExpected,
			SubjectKind: queue.SubjectKindDefinition,
			SubjectID:   def,
			Payload:     pgActualVsExpectedEvidencePayload(t, def, start, end, snapshotID),
		})
	}
	if _, err := save(definition, "2026-12-01", "2026-12-05", strings.Repeat("1", 32)); err != nil {
		t.Fatalf("first save: %v", err)
	}
	// 同键、不同快照内容（snapshot_id 不同）→ 库侧部分唯一索引拒写。
	_, err := save(definition, "2026-12-01", "2026-12-05", strings.Repeat("2", 32))
	if !errors.Is(err, queue.ErrEvidenceIdempotencyConflict) {
		t.Fatalf("duplicate key err = %v, want ErrEvidenceIdempotencyConflict", err)
	}
	var rows int
	if err := store.Pool().QueryRow(ctx, `SELECT count(*) FROM run.run_evidence
		WHERE kind = 'actual_vs_expected'`).Scan(&rows); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("rows = %d, want 1 (duplicate key must not insert a second row)", rows)
	}
	// 换周期 / 换定义 → 均可写。
	if _, err := save(definition, "2026-12-01", "2026-12-06", strings.Repeat("3", 32)); err != nil {
		t.Fatalf("different period must be accepted: %v", err)
	}
	other := strings.Repeat("e", 64)
	if _, err := save(other, "2026-12-01", "2026-12-05", strings.Repeat("4", 32)); err != nil {
		t.Fatalf("different definition must be accepted: %v", err)
	}
}

func TestPGEvidence_UniqueIndexRejectsDuplicateRevalidationTriggerKey(t *testing.T) {
	store := newStore(t)
	ctx := t.Context()
	ev := store.Evidence()
	const definition = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	const at = "2026-12-08T09:00:00Z"
	const ref = "report://core/revalidation/snapshot_changed"

	save := func(kind, sourceRef, observedAt, id string) (*queue.EvidenceRecord, error) {
		return ev.SaveEvidence(ctx, &queue.EvidenceRecord{
			Kind:        queue.EvidenceKindRevalidationTrigger,
			SubjectKind: queue.SubjectKindDefinition,
			SubjectID:   definition,
			Payload:     pgTriggerEvidencePayload(t, definition, kind, sourceRef, observedAt, id),
		})
	}
	if _, err := save("snapshot_changed", ref, at, strings.Repeat("a", 32)); err != nil {
		t.Fatalf("first save: %v", err)
	}
	// 同 (definition_hash, kind, source_ref, observed_at)、不同 trigger_id / 内容 → 拒写。
	_, err := save("snapshot_changed", ref, at, strings.Repeat("b", 32))
	if !errors.Is(err, queue.ErrEvidenceIdempotencyConflict) {
		t.Fatalf("duplicate key err = %v, want ErrEvidenceIdempotencyConflict", err)
	}
	// 换 source_ref / 换 kind / 换 observed_at → 均可写（四键各自生效）。
	if _, err := save("snapshot_changed", "report://core/revalidation/other", at, strings.Repeat("c", 32)); err != nil {
		t.Fatalf("different source_ref must be accepted: %v", err)
	}
	if _, err := save("label_changed", ref, at, strings.Repeat("d", 32)); err != nil {
		t.Fatalf("different trigger kind must be accepted: %v", err)
	}
	if _, err := save("snapshot_changed", ref, "2026-12-08T09:00:01Z", strings.Repeat("e", 32)); err != nil {
		t.Fatalf("different observed_at must be accepted: %v", err)
	}
	var rows int
	if err := store.Pool().QueryRow(ctx, `SELECT count(*) FROM run.run_evidence
		WHERE kind = 'revalidation_trigger'`).Scan(&rows); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 4 {
		t.Fatalf("rows = %d, want 4 (one per distinct key; duplicate key inserted none)", rows)
	}
}

// barrierEvidence 让两个并发请求都在第一次按主体读到空之后才继续写，从而稳定复现
// 「并发首写都没看到既有行」的窗口（不用 time.Sleep）。
type barrierEvidence struct {
	inner interface {
		ListEvidenceBySubject(context.Context, string, string) ([]*queue.EvidenceRecord, error)
		SaveEvidence(context.Context, *queue.EvidenceRecord) (*queue.EvidenceRecord, error)
	}
	mu      sync.Mutex
	arrived int
	target  int
	gate    chan struct{}
}

func newBarrierEvidence(inner interface {
	ListEvidenceBySubject(context.Context, string, string) ([]*queue.EvidenceRecord, error)
	SaveEvidence(context.Context, *queue.EvidenceRecord) (*queue.EvidenceRecord, error)
}, target int) *barrierEvidence {
	return &barrierEvidence{inner: inner, target: target, gate: make(chan struct{})}
}

func (b *barrierEvidence) ListEvidenceBySubject(ctx context.Context, subjectKind, subjectID string) ([]*queue.EvidenceRecord, error) {
	out, err := b.inner.ListEvidenceBySubject(ctx, subjectKind, subjectID)
	if err != nil {
		return nil, err
	}
	b.mu.Lock()
	b.arrived++
	if b.arrived == b.target {
		close(b.gate)
	}
	b.mu.Unlock()
	<-b.gate
	return out, nil
}

func (b *barrierEvidence) SaveEvidence(ctx context.Context, rec *queue.EvidenceRecord) (*queue.EvidenceRecord, error) {
	return b.inner.SaveEvidence(ctx, rec)
}

type staticMonitorReporter struct{ body []byte }

func (r staticMonitorReporter) Report(context.Context, monitor.Target) ([]byte, error) {
	return r.body, nil
}

func TestPGEvidence_ConcurrentFirstReportKeepsOneRowAndIsIdempotent(t *testing.T) {
	store := newStore(t)
	ctx := context.Background()
	service := monitor.New(monitor.Deps{
		Reporter: staticMonitorReporter{body: pgMonitorSnapshot(t, pgMonitorDefinition, "2026-12-01", "2026-12-05")},
		Evidence: newBarrierEvidence(store.Evidence(), 2),
	})
	target := monitor.Target{
		Spec:        pgMonitorSpec(t),
		Tolerance:   pgMonitorTolerance(t),
		PeriodStart: "2026-12-01",
		PeriodEnd:   "2026-12-05",
	}
	type outcome struct {
		result monitor.Result
		err    error
	}
	out := make(chan outcome, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := service.Report(ctx, target)
			out <- outcome{result: result, err: err}
		}()
	}
	wg.Wait()
	close(out)

	created := 0
	var id string
	for item := range out {
		if item.err != nil {
			t.Fatalf("concurrent Report: %v", item.err)
		}
		if item.result.EvidenceID == "" {
			t.Fatal("concurrent Report returned empty evidence id")
		}
		if id == "" {
			id = item.result.EvidenceID
		} else if item.result.EvidenceID != id {
			t.Fatalf("concurrent Reports saw different evidence ids: %q vs %q", id, item.result.EvidenceID)
		}
		if item.result.Created {
			created++
		}
	}
	if created != 1 {
		t.Fatalf("created = %d, want exactly 1 (loser must read back existing and return created=false)", created)
	}
	var rows int
	if err := store.Pool().QueryRow(ctx, `SELECT count(*) FROM run.run_evidence
		WHERE kind = 'actual_vs_expected' AND subject_id = $1`, pgMonitorDefinition).Scan(&rows); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("rows = %d, want 1", rows)
	}
}

type staticRevalidationSource struct{}

func (staticRevalidationSource) Observe(_ context.Context, target revalidation.Target) (revalidation.Response, error) {
	kinds := []lifecycle.TriggerKind{
		lifecycle.TriggerSnapshotChanged,
		lifecycle.TriggerLabelChanged,
		lifecycle.TriggerDefinitionChanged,
		lifecycle.TriggerExecutionSemanticsChanged,
		lifecycle.TriggerDriftDetected,
		lifecycle.TriggerCostCapacityInvalid,
		lifecycle.TriggerDependencyUpgraded,
		lifecycle.TriggerDormantRestart,
	}
	sources := make([]revalidation.Source, 0, len(kinds))
	for _, kind := range kinds {
		sources = append(sources, revalidation.Source{
			Kind:      string(kind),
			State:     string(lifecycle.TriggerNotFired),
			SourceRef: "report://core/revalidation/" + string(kind),
		})
	}
	return revalidation.Response{
		DefinitionHash: target.DefinitionHash,
		ObservedAt:     pgRevalidationObservedAt,
		Sources:        sources,
	}, nil
}

func TestPGEvidence_ConcurrentFirstEvaluateKeepsEightRowsAndIsIdempotent(t *testing.T) {
	store := newStore(t)
	ctx := context.Background()
	service := revalidation.New(revalidation.Deps{
		Source:   staticRevalidationSource{},
		Evidence: newBarrierEvidence(store.Evidence(), 2),
	})
	target := revalidation.Target{DefinitionHash: pgRevalidationDefinition, ObservedAt: pgRevalidationObservedAt}
	type outcome struct {
		result revalidation.Result
		err    error
	}
	out := make(chan outcome, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := service.Evaluate(ctx, target)
			out <- outcome{result: result, err: err}
		}()
	}
	wg.Wait()
	close(out)

	results := make([]revalidation.Result, 0, 2)
	for item := range out {
		if item.err != nil {
			t.Fatalf("concurrent Evaluate: %v", item.err)
		}
		if len(item.result.Triggers) != 8 {
			t.Fatalf("triggers = %d, want 8", len(item.result.Triggers))
		}
		results = append(results, item.result)
	}
	for i := range results[0].Triggers {
		if results[0].Triggers[i].EvidenceID != results[1].Triggers[i].EvidenceID {
			t.Fatalf("triggers[%d] ids differ: %q vs %q", i,
				results[0].Triggers[i].EvidenceID, results[1].Triggers[i].EvidenceID)
		}
	}
	var rows int
	if err := store.Pool().QueryRow(ctx, `SELECT count(*) FROM run.run_evidence
		WHERE kind = 'revalidation_trigger' AND subject_id = $1`, pgRevalidationDefinition).Scan(&rows); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if rows != 8 {
		t.Fatalf("rows = %d, want 8 (one per idempotency key)", rows)
	}
}
