# TASKS 归档 — 2026-12

> **本文件收 2026-12 收口的任务原文、施工记录、验收输出与破坏验证。** 活跃层（[`../TASKS.md`](../TASKS.md)）只装未做的事。
> 检索：`grep -n "<任务ID或commit>" docs/archive/tasks-archive-2026-12.md`。

## 检索索引

| ID | 标题 | 收口日期 | commit | 证据 |
|---|---|---|---|---|
| `ORCH-V32-P3-PREMARKET-JOB` | 盘前固定时点作业（`I-V32.P3`，验收 `E-V32-2`） | 2026-12-16 | 作业骨架 `90080bb`；探针 + 读回面 PR #14 merge `0ec6329` | 真栈 5/5（QA 2026-12-16）；[原文](#ORCH-V32-P3-PREMARKET-JOB) |
| `ORCH-V32-P3-PREMARKET-READBACK` | 盘前结论证据读回面（主单 `ORCH-V32-P3-PREMARKET-JOB` 的子单） | 2026-12-16 | PR #14 merge `0ec6329` | [原文](#orch-v32-p3-premarket-readback) |
| `ORCH-V2-P1D-GRID-BUDGET` | 网格搜索预算硬闸 + 结果复用（`I-V24.P6`） | 2026-12-01 | 见下表「施工记录」 | `go test ./internal/plan -run TestPlateauBudget -v`；[ADR 0003](../adr/0003-grid-budget-and-result-reuse.md) |
| `ORCH-V2-P2B-SHADOW-JOB` | 影子任务的车道隔离 + 证据（`I-V25.P4`） | 2026-12-01 | 见下表「施工记录」 | `go test ./internal/queue -run TestShadowJob -v`；[ADR 0004](../adr/0004-shadow-lane-isolation.md) |
| `ORCH-V2-P2D-SKILL-EXEC` | 技能宿主执行（`I-V40.P3`：独立车道 + 锁定参数原字节 + 证据合并 + 调度触发） | 2026-12-04（第一切片 2026-12-01） | 见下表「收口记录」 | `go test ./internal/queue -run 'TestSkillExecution\|TestSkillHostWritesMergedEvidence\|TestSkillScheduler' -v`；[ADR 0005](../adr/0005-skill-host-execution.md) |
| `ORCH-V2-V43-P5-REPORT-EVIDENCE` | 报告类证据入账（B1/B2 本仓已落；B3 core 写 OOS 证据 + 消费） | 2026-12-15 | core `1a5535b`（PR #18） | 归档「2026-12-15 收口」节；core `go test ./cmd/analysis/ -run 'TestOOSEvidence|...'` |
| `ORCH-TEST-PROMOTION-REVIEW-RED` | `TestPromotionReviewEndpoint` 既有红（有限期例外的到期判定 vs 用例死写日期） | 2026-12-15（2026-12-18 复核绿） | PR #1 merge `7047025`（测试腿 `54a8127`，归档 `4471d2d`） | `go test ./internal/httpapi -run TestPromotion -count=1 -v`；全量 `go test ./... -count=1 -coverprofile`（total 56.9% ≥ 门 51%）；2026-12-18 复核全仓 ok（total 57.5%） |
| `ORCH-V27-WFA-SPLIT-SINGLE-SOURCE` | 见原文标题 | 2026-12 | 见原文 | [原文](#ORCH-V27-WFA-SPLIT-SINGLE-SOURCE) |
| `ORCH-V3-M3A-DUAL-RUN-CONTROL` | 见原文标题 | 2026-12 | 见原文 | [原文](#ORCH-V3-M3A-DUAL-RUN-CONTROL) |
| `ORCH-V3-M3B-MONITOR-SCHEDULE` | 见原文标题 | 2026-12 | 见原文 | [原文](#ORCH-V3-M3B-MONITOR-SCHEDULE) |
| `ORCH-V3-M3C-REVALIDATION` | 见原文标题 | 2026-12 | 见原文 | [原文](#ORCH-V3-M3C-REVALIDATION) |
| `ORCH-V3-M4-MODEL-EVAL` | 见原文标题 | 2026-12 | 见原文 | [原文](#ORCH-V3-M4-MODEL-EVAL) |
| `ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX` | 见原文标题 | 2026-12 | 见原文 | [原文](#ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX) |

---

## 2026-12-01 收口

来源：`tellurion-docs:docs/design/v2-0-implementation-design.md` §V-24 实现步骤 `I-V24.P6`（完/败态「超预算拒绝并报告」）与证据行 `E-V24-2`（判据 `go test ./internal/analysis -run TestPlateauSelect -v` + 报告 + `repoguard`；本条目承担 **orch 腿**：预算控制与结果缓存）。

#### ORCH-V2-P1D-GRID-BUDGET ✅ 2026-12-01

- **① 目标**：网格搜索的**算力预算**与**结果复用**在编排面落地：预算当硬闸（超预算整单不排、回报判决）；复用必须能证明「与重算同值」（同身份 + 同结果指纹），同身份出现两个不同指纹即判不确定性并留证。
- **② 上下文**：`POST /api/runs/parents` 的请求体是 `tellurion-contracts` 的冻结形状（`ParentSubmitRequest`），塞不进预算与口径；`dataset_snapshot_hash` / `engine_version` 不在 RunSpec 里（core 运行时由 data 侧 resolve、引擎版本是部署事实），编排面无法自行推导。既有冻结面：`run_artifacts`（三 hash + 指针）已同时持有完整求值身份与结果指纹，可直接当「既有结论」的索引；`run.backtest_jobs.request_hash` 是 canonical RunSpec 的 sha256。
- **③ 要求**：新增 `POST /api/runs/grid`（orch 自有 wire）：`budget.max_evaluations` 必填，`required = planned - reused > budget` ⇒ 422 `budget_exceeded` + 判决，**不落父行、不落子 run**；复用按 `request_hash × dataset_snapshot_hash × engine_version` 取 `status=completed AND result_status=completed` 且带 `artifact_uri + artifact_hash` 的既有结论；命中的子 run **照常入队**后经 `CacheCompleter.CompleteFromCache` 收尾（不改计划身份）并落 `kind=reuse` 证据；同身份多指纹 ⇒ 不复用、落 `kind=reuse_conflict`（全部来源）；同请求不同口径 ⇒ `caliber_mismatches` 回报差异。
- **④ 约束与非目标**：只改 `tellurion-orchestration`；不动 contracts；不读结果内容（只拿指针 + hash）；不复用「跑失败 / 结论无效」的 run；不自动替调用方补口径；跨提交的累计配额（按项目 / 按日）不在本单。
- **⑤ 验收**：`go test ./internal/plan -run TestPlateauBudget -v`（硬闸拒绝、零计划、required/reused 口径、计划身份不随缓存漂移、冲突/口径差异进判决）；`go test ./internal/parents -run TestSubmitGridBudgetAndReuse -v`（拒绝不落行、命中收尾 + 留证、重放幂等、冲突留证、能力缺失 fail-closed）；`go test ./internal/queue -run "TestReuseIndexMemory|TestCompleteFromCache|TestReuseEvidenceKinds"`；`go test ./internal/pgstore -run "TestPGReuseIndex|TestPGCompleteFromCache|TestPGEvidence_AcceptsReuseKinds"`（真库）；`go test ./internal/httpapi -run TestSubmitGridHTTP`；收口跑 `go build ./... && go vet ./... && go test ./...`。
- **⑥ 边界**：落点 `internal/plan`（预算判定）、`internal/queue`（身份 / 复用门 / 缓存收尾 / 证据 kind）、`internal/pgstore`（联表查询 + 收尾 SQL）、`internal/parents`（提交路径编排）、`internal/httpapi`（wire + 错误码）。不碰 `worker.go` 的领取语义（收尾只接受从未被领取的行）。

> **施工记录（2026-12-01，commit 见 `git log --oneline -- docs/archive/tasks-archive-2026-12.md`）**
>
> - 新增：`internal/queue/reuse.go`（`EvaluationIdentity` / `ReuseEvidence` / `ReuseLookup` / `ReuseConflict` / `CaliberMismatch` / `ReuseIndex` / `CacheCompleter`）、`internal/queue/reuse_memory.go`（内存实现）、`internal/plan/budget.go`（`SearchBudget` / `PlanGrid` / `BudgetReport` / `BudgetExceededError`）、`internal/pgstore/reuse.go`（`Store.ReuseIndex()` + `Queue.CompleteFromCache`）、`internal/httpapi/grid.go`（`POST /api/runs/grid`）、`internal/parents.Service.SubmitGrid`（及其 `applyReuse` / `ensureEvidence`）。
> - 修改：`internal/queue/errors.go`（`ErrReuseConflict`）、`internal/queue/evidence.go`（`kind ∈ {reuse, reuse_conflict}` + 载荷校验）、`internal/queue/artifact_memory.go`（`snapshot()`）、`internal/queue/ddl.go`（词表约束替换 + `backtest_jobs_request_hash_idx`）、`internal/httpapi/api.go`（`WithReuseIndex`、父 service 收尾统一构造、422 分类）、`internal/httpapi/policy.go`（新路由策略）、`cmd/orchestrationservice/main.go`（装配 `Reuse` + 编译期断言）。
> - 判据实跑（真库 `postgres://…:5432/tellurion_orchestration_test`）：
>   - `go test ./internal/plan -run TestPlateauBudget -v` → `ok`（7 个子用例全绿）；
>   - `go test ./internal/parents -run TestSubmitGridBudgetAndReuse -v` → `ok`（9 个子用例全绿）；
>   - `go test ./internal/queue -run "TestReuseIndexMemory|TestCompleteFromCache|TestReuseEvidenceKinds"` → `ok`；
>   - `go test ./internal/pgstore -run "TestPGReuseIndex|TestPGCompleteFromCache|TestPGEvidence_AcceptsReuseKinds"` → `ok`（连真库跑，迁移的「先删后加」约束替换一并验证）；
>   - `go test ./internal/httpapi -run TestSubmitGridHTTP` → `ok`（202 / 200 / 422 / 400 四条路径）。
> - 全量：`go test ./... -count=1 -cover` 全绿；覆盖率 `internal/plan 88.2%`、`internal/queue 92.9%`、`internal/pgstore 85.9%`、`internal/httpapi 84.4%`、`internal/parents 71.5%`（本单新增函数 `SubmitGrid 93.3% / budgetReportOf 100% / ensureEvidence 91.7% / applyReuse 84.2%`；`internal/parents` 的缺口是既有未覆盖路径 `Get 0%` / `walkForwardLegs 0%` / `SyncSummary 48.6%`，本单未触碰）。
> - **破坏验证**：在临时目录副本（`%TEMP%\orch-break-verify`，非共享工作树）把 `internal/plan/budget.go` 的超预算分支改成 `if false && plan.Report.Exceeded()` ⇒ `TestPlateauBudget/超预算整单不排` 红（`PlanGrid error = <nil>, want ErrBudgetExceeded`）；逐字节还原后同命令 `ok`。副本已删除。
> - 已知欠账（不在本单）：① `internal/parents` 包级覆盖率仍低于 80%（既有路径缺口）；② 跨提交的累计算力配额未实现；③ 声明口径无法被编排面独立证实（只能让错误可见，见 ADR 0003 风险段）。

#### ORCH-V2-P2B-SHADOW-JOB ✅ 2026-12-01

- **① 目标**：把「影子对照任务」在编排面排得出来，并且**收拾得干净**：影子跑在独立车道，既不占主任务的排队深度、也不抢主任务的领取次序，更不能改主任务的结果；每次影子提交都留下可复核的对照坐标证据。
- **② 上下文**：`tellurion-strategy` 侧已落基线身份（`baseline_run_spec_hash`）与影子门禁，orch 侧只缺「把它排出去」这一腿。`run.backtest_jobs` 只有一个 `priority` 列可承载车道（无新表），`run.run_evidence` 已在前一单把词表扩到四项。**不做自动影子**：只有显式 `POST /api/runs/shadow` 才生成（主任确认：自动影子会让「谁排的、花谁的钱」不可归因）。
- **③ 要求**：影子行固定 `priority = ShadowPriority`（`-1<<20`）、**不带** `parent_job_id`（不参与父计划汇总）、幂等键统一加 `shadow:` 前缀；主车道深度检查**排除**影子行，影子另设上限 `MaxShadowPending`（默认 64）超限回 `ErrShadowLaneFull`（HTTP 429 `shadow_lane_full`）；领取按 `priority` 升序，故影子永远排在主任务之后；每次提交落 `kind=shadow` 证据（`candidate_run_id` / `baseline_run_id` / `baseline_run_spec_hash` / `shadow_spec_hash`）。
- **④ 约束与非目标**：只改 `tellurion-orchestration`；不碰 `queue.JobQueue` 的 10 方法冻结面（能力走可选接口与 `ListFilter.Priority` 点查）；不新开表、不改 contracts；不做自动影子、不做影子结果的自动比对（比对在 strategy 侧）；不做影子的独立配额计量（只有深度上限）。
- **⑤ 验收**：`go test ./internal/queue -run TestShadowJob -v`（保留优先级 + 不挂父 + `shadow:` 前缀 + 证据 + 优先级点查；重放不重复留证；坐标不全拒；影子不占主车道深度；影子车道满不影响主任务；领取主任务优先）；`go test ./internal/httpapi -run TestSubmitShadowHTTP`（202/200/400/429）；`go test ./internal/pgstore -run "TestPGShadowLane|TestPGShadowClaimOrder"`（真库）；收口跑 `go build ./... && go vet ./... && go test ./...`。
- **⑥ 边界**：落点 `internal/queue`（`shadow.go` / 内存车道的深度分流 / 证据 kind / 词表与索引）、`internal/pgstore`（`Enqueue` 深度分流 + `List` 优先级过滤）、`internal/httpapi`（wire + 429）。不碰 `worker.go` 的领取实现（只依赖既有的 `priority ASC` 次序），不碰父计划汇总路径。

> **施工记录（2026-12-01，commit 见 `git log --oneline -- docs/archive/tasks-archive-2026-12.md`）**
>
> - 新增：`internal/queue/shadow.go`（`ShadowPriority` / `DefaultMaxShadowPending` / `ResolveShadowLaneDepth` / `ShadowBaseline` / `ShadowRequest` / `ShadowRun` / `ShadowService.Submit`）、`internal/httpapi/shadow.go`（`POST /api/runs/shadow`）、测试 `internal/queue/shadow_test.go`、`internal/httpapi/shadow_test.go`、`internal/pgstore/shadow_test.go`、[ADR 0004](../adr/0004-shadow-lane-isolation.md)。
> - 修改：`internal/queue/memory.go`（`Enqueue` 按车道分流 + `pendingLocked` 排除影子 + `shadowPendingLocked`）、`internal/queue/model.go`（`ListFilter.Priority`）、`internal/queue/evidence.go`（`kind=shadow` + 载荷校验）、`internal/queue/ddl.go`（词表含 `shadow`、`backtest_jobs_priority_status_idx`）、`internal/pgstore/queue.go`（深度分流 + `List` 的 `$5::int IS NULL OR priority = $5`）、`internal/pgstore/store.go`（`MaxShadowPending`）、`internal/httpapi/api.go`（`ShadowService` 构造、路由、429 分类）、`internal/httpapi/policy.go`（新路由策略）、`internal/httpapi/g2_test.go`（路由普查加入影子路由）。
> - 判据实跑（真库 `postgres://…:5432/tellurion_orchestration_test`）：
>   - `go test ./internal/queue -run TestShadowJob -v` → `ok`（6 个子用例全绿）；
>   - `go test ./internal/httpapi -run TestSubmitShadowHTTP` → `ok`（202 / 200 / 400 / 429 四条路径）；
>   - `go test ./internal/pgstore -run "TestPGShadowLane|TestPGShadowClaimOrder"` → `ok`（真库：影子车道满不影响主任务、领取次序主任务优先）。
> - 全量：`go build ./... && go vet ./... && go test ./... -count=1 -cover` 全绿；覆盖率 `internal/queue 92.1%`、`internal/pgstore 85.9%`、`internal/httpapi 84.4%`、`internal/plan 88.2%`、`internal/parents 71.5%`、`internal/replay 100%`。
> - **破坏验证**：在临时目录副本（`%TEMP%\orch-break-verify-v25`，非共享工作树）把 `internal/queue/memory.go` 的 `pendingLocked` 改回「计全部 pending（含影子）」⇒ `TestShadowJob/影子不占主车道深度` 红（`primary enqueue with a shadow pending: queue: queue full: pending depth reached 1`）；还原后同命令 `ok`。副本已删除。
> - 施工中修掉的两个真缺陷：① **迁移不可重放**——前一单留下的 `reuse` 版 CHECK 词表在库里已有 `shadow` 行时，重放会在 `ADD CONSTRAINT` 上报 `is violated by some row`，服务再也起不来；改为**只有一对** DROP/ADD 且直接用最终五项词表，并在 `ddl_test.go` 加「词表只能加一次」的守卫。② `internal/pgstore/queue.go` 被写成带 UTF-8 BOM 的文件，编译报 `invalid BOM in the middle of the file`；已去 BOM 并把「本仓 Go 文件不带 BOM」当作事实核过（全仓仅此一处）。
> - 已知欠账（不在本单）：① 影子没有独立配额计量（只有 pending 深度上限），长时间高频影子仍会与主任务争 worker 时间片；② 影子结果与基线的**自动**比对不在编排面（strategy 侧负责），本单只保证坐标可查；③ 影子车道的 `priority` 是保留值，未来若引入多级优先级需重新确认 `-1<<20` 不撞号。

#### ORCH-V2-P2D-SKILL-EXEC ✅ 2026-12-04（2026-12-01 第一切片 / 证据合并 / 调度切片，2026-12-04 收口）

- **① 目标**：在「领取 → 执行 → 写回」回路上加**技能宿主**分支：技能任务排得出来、跑得掉、失败可重试可告警，并且每次执行都留下能独立回答「执行了什么 / 用什么口径 / 谁提交的 / 几次尝试 / 什么终态 / 落在哪个 core run」的证据。
- **② 上下文**：本单 2026-12-01 曾以「三条前置实测都不存在」挂起。**同日复核后三条全部过期**：`tellurion-agent` 已落 `pkg/ai/skill`（`SkillSpec` 含锁定参数 / 输入白名单 / 产物 schema / 版本，`Host.Invoke` 只经 `tools.Registry.Execute` 且审计 fail-closed；`b67bfc8`/`211903e`/`1ac6aef`）；`tellurion`（core）已在 `POST /api/backtest` 强制 `locked_params` 三键与三码（`754cfd9`）；`tellurion-contracts` 仍然没有技能 wire，但**不需要**——执行只经 core 的既有 API。另有两条架构事实决定了落点：worker 进程在 core（本仓 `internal/queue/worker.go` 只是注册表 / 心跳 / drain），`run.backtest_jobs.request_json` 必须是 `contracts.BacktestRequest`。
- **③ 要求**：独立车道 `run.skill_jobs`（与 `run.backtest_jobs` 零交集，外部 `Claim` 看不见）；`locked_params` 按**提交方原字节**存（TEXT）并原样下发（不改值、不补默认键）；宿主按「可重试 → attempts+1 / 回 pending / 耗尽 failed+告警」与「不可重试 → 立即 failed + 原码 + 告警」两分类写回；任务面 `POST /api/runs/skills` + `GET /api/runs/skills/{id}` 与既有 runs 端点同级鉴权 + 限流，提交人落 `submitted_by`；`CORE_BACKTEST_URL` 为空 ⇒ 不注册任务面、不起宿主、不做回收（fail-closed）。
- **④ 约束与非目标**：只改 `tellurion-orchestration`；不改 contracts、不建 `SkillSpec` 镜像、不 mock 上游、不在本仓补锁定参数默认值；不碰 `JobQueue` 的 10 方法冻结面；不做技能的自动触发、不做结果比对、不做技能注册表校验。
- **⑤ 验收**：`go test ./internal/queue -run TestSkillExecution -v`（成功 + 逐字节一致 / 可重试再成功 / 耗尽 + 告警 / 400 立即失败带码）；`TestSkillValidateDoesNotCheckLockedParamKeys`、`TestSkillJobIsSeparateLane`、`TestSkillJobIdempotency`、`TestReapExpiredSkillJobs`；`go test ./internal/coreskill`（原字节拼接 + 可重试分类 + 无 id 拒绝）；`go test ./internal/httpapi -run "TestSubmitSkillHTTP|TestGetSkillHTTP|TestG2"`；`go test ./internal/pgstore -run TestPGSkill`（真库）；收口跑 `go build ./... && go vet ./... && go test ./...`。
- **⑥ 边界**：落点 `internal/queue`（`skilljob.go` / `skilljob_memory.go` / `ddl.go`）、`internal/coreskill`（执行端）、`internal/pgstore`（`skilljobs.go` + `testdb` 清表清单）、`internal/httpapi`（`skills.go` + 路由 / 策略 / 路由普查 + `auth.go` 身份入上下文）、`cmd/orchestrationservice`（装配与宿主 loop）。

> **施工记录（2026-12-01，commit 见 `git log --oneline -- docs/archive/tasks-archive-2026-12.md`）**
>
> - 新增：`internal/queue/skilljob.go`（`SkillJob` / `SkillJobInput.Validate` / `SkillJobStore` / `SkillExecutor` / `SkillExecError` / `SkillAlarm` / `SkillHost`）、`internal/queue/skilljob_memory.go`（内存实现）、`internal/coreskill/client.go`（`POST /api/backtest`，锁定参数字节拼接）、`internal/pgstore/skilljobs.go`（`FOR UPDATE SKIP LOCKED` 领取 + 写回 + 回收）、`internal/httpapi/skills.go`、[ADR 0005](../adr/0005-skill-host-execution.md)、测试 `internal/queue/skilljob_test.go`、`internal/coreskill/client_test.go`、`internal/httpapi/skills_test.go`、`internal/pgstore/skilljobs_test.go`。
> - 修改：`internal/queue/ddl.go`（**只追加** `run.skill_jobs` + 幂等键唯一 + 领取索引 + `(status, lease_until)`）、`internal/httpapi/api.go`（`WithSkillJobs` + 两条路由）、`internal/httpapi/policy.go`（两条 service 角色）、`internal/httpapi/g2_test.go`（路由普查加两行）、`internal/httpapi/auth.go`（`principalCtxKey` + `principalOfRequest`，放行身份入上下文）、`cmd/orchestrationservice/main.go`（`Skills` 依赖、`-core-backtest-url` / `-core-token` / `-skill-interval` / `-skill-lease`、宿主 loop、回收扩到技能车道、`logSkillAlarm`、路由总数 19→21）、`cmd/orchestrationservice/main_test.go`（Options 7→8 + `Skills=nil` 时退回 7）、`internal/testdb`（Reset 加第九张表）、`internal/pgstore/pgstore_test.go`（表清单）、`internal/queue/ddl_test.go`（表清单 + TEXT 列 / 索引断言）。
> - 判据实跑（真库 `postgres://…:5432/tellurion_orchestration_test`）：
>   - `go test ./internal/queue -run TestSkillExecution -v` → `ok`（4 个子用例全绿：`success_keeps_locked_params_verbatim` / `retryable_failure_returns_to_pending_then_succeeds` / `attempts_exhausted_fails_and_alarms` / `non_retryable_400_fails_immediately_with_code`）；
>   - `go test ./internal/queue -run "TestSkill|TestReapExpiredSkillJobs"` → `ok`；
>   - `go test ./internal/coreskill` → `ok`（逐字节拼接 `{"locked_params":<原字节>,…}`；400 三码不可重试；2xx 无 id 拒绝）；
>   - `go test ./internal/httpapi -run "TestSubmitSkillHTTP|TestGetSkillHTTP"` → `ok`（202 / 200 / 400 / 409 / 200 读面 / 404）；
>   - `go test ./internal/pgstore -run TestPGSkill` → `ok`（真库：原字节往返、幂等判据、租约回收、非 owner 拒写、主车道不可见）。
> - 三条前置的复核命令与输出（照抄）：
>   - `go test ./pkg/ai/skill -count=1`（`tellurion-agent`）→ `ok tellurion-agent/pkg/ai/skill 0.052s`；`git log --oneline -1 -- pkg/ai/skill` → `1ac6aef feat(backtest): I-V40.P2 …`；
>   - `go test ./cmd/analysis -run TestLockedParams -v`（`tellurion`）→ 12 个 `TestLockedParams_*` 全 `PASS`、`ok tellurion/cmd/analysis 0.086s`；`git log --oneline -1 -- cmd/analysis/backtest_locked_params.go` → `754cfd9 …`；`locked_params|LockedParams` 在 Go 文件里 **71 处 / 11 文件**；
>   - `tellurion-contracts`（v0.14.0 `7f85f3e`）`grep -i "skill|locked_params" *.go` → `No matches found`（仍然没有，但本单不需要新 wire）。
> - 全量：`go build ./... && go vet ./... && go test ./... -count=1 -cover` 全绿；覆盖率 `internal/queue 89.5%`、`internal/coreskill 82.3%`、`internal/pgstore 84.5%`、`internal/httpapi 84.3%`、`internal/plan 88.2%`、`internal/parents 71.5%`、`internal/replay 100%`、`cmd/orchestrationservice 39.8%`（`internal/queue` 由 92.1% 降到 89.5%：新增约 700 行含 panic 分支与 loop 退出路径，未覆盖集中在 `NewSkillHost` 的 panic 与 `SkillHost.Run` 的日志分支）。
> - **破坏验证**：在临时目录副本（`%TEMP%\orch-break-verify-v40`，非共享工作树）把 `internal/queue/skilljob_memory.go` 的入队改成 `LockedParams: []byte("{}")`（模拟「orch 侧丢参数 / 补默认值」）⇒ `TestSkillExecution/success_keeps_locked_params_verbatim` 红：`executor received locked_params = "{}", want "{\"fill_timing\":\"next_open\",\"slippage_rate\":0.00030,\"commission_rate\":0.0001}" (verbatim)`；还原后同命令 `ok`。副本已删除。
> - 施工中修掉的两个真缺陷：① `claimSkillSQL` 的 `RETURNING` 用了裸列名，而该语句 `UPDATE … FROM (SELECT …) AS c` 里外层 `j` 与子查询 `c` 都有 `id` ⇒ PG 报 `column reference "id" is ambiguous`；改为从 `skillCols` 派生带 `j.` 前缀的列表（一份列名两处派生，防再次漂移）。② `internal/testdb` 的 `Reset` 是固定表清单，漏 `run.skill_jobs` ⇒ 用例之间互相看见对方的行（`created=false`）；已加进 TRUNCATE。
> - **幂等收口（2026-12-01 同日追加，core `c05784a`）**：core 的 `POST /api/backtest` 已认 `Idempotency-Key`。`internal/coreskill` 每次调用带 `skill-job:<job_id>`（job id 派生、重试恒定），并解析 `Idempotent-Replay: true` 到 `SkillOutcome.Replayed`（宿主记日志）。判据 `go test ./internal/coreskill -run "TestExecuteSendsIdempotencyKeyDerivedFromJobID|TestHostRetryCreatesSingleCoreRun"` → `ok`（假 core：第一次建 run 后掐断连接、第二次同键 → **只建 1 个 run**、两次请求键相同、任务落 completed 且 `core_run_id` 为那唯一 run）。ADR 0005 的旧代价「core 不认 Idempotency-Key」已销掉，改为「已依赖 core 幂等入口 + 同步腿内存表的残余边界」。
> - 已知欠账（不在本单）：① 告警只有进程日志（与主队列 `attempts_exhausted` 同一条处置：可查即告警面）；② 技能证据与 `run.run_evidence` 分家，等 `run_evidence` 支持 `subject_kind` / `subject_id` 时合并（ADR 0005「重开条件」）；③ 门禁自动触发技能未做（显式提交才生成）；④ core **同步腿**的幂等表仍在进程内存，重启后紧接着的那次重试仍可能建第二个 run（归属 core 落 `run.idempotency_keys`）。

##### 证据表合并（2026-12-01，ADR 0005 重开条件销账）

- **① 目标**：接 ADR 0005 的重开条件——把 `run.run_evidence` 扩成支持 `subject_kind` / `subject_id`，让技能证据与回测证据落同一张表、同一套字段语义，然后销掉「等证据表支持 subject 再合并」这条边界。
- **② 要求**：迁移守卫式可重放（不留中间态）；旧 `kind` 的行仍可读可查；技能七项（技能名/版本、`locked_params` 原字节 + hash、提交人、尝试次数、终态 + 错误码、`core_run_id`）合并后一次查全，不要求调用方拼两张表；主体缺失或与 `kind` 不匹配 ⇒ 拒收。
- **③ 落点**：`internal/queue/evidence.go`（主体归一 / `validateSkillPayload` / `ListEvidenceBySubject`）、`evidence_memory.go`、`internal/pgstore/evidence.go`、`internal/queue/ddl.go`、`internal/queue/skilljob.go`（宿主写证据）、`internal/httpapi/skills.go`（读面）+ `api.go` / `policy.go` / `g2_test.go`、`cmd/orchestrationservice/main.go`（装配 `Evidence`）、文档（ADR 0005 / db-schema / api-schema / dataflow / ARCHITECTURE / TASKS / README / AGENTS）。
- **④ DDL（只前滚，不改原 `CREATE TABLE` 文本）**：`run_id` 由 `DO` 块守卫 `DROP NOT NULL`；`ADD COLUMN IF NOT EXISTS subject_kind / subject_id`；回填 `UPDATE … WHERE subject_kind IS NULL AND run_id IS NOT NULL`（`DO` 块 + `IF NOT EXISTS` 守卫，已回填直接 `RETURN`）；`run_evidence_subject_paired` / `run_evidence_subject_kind_known` 两个 CHECK 由 `pg_constraint` 守卫 `ADD`；`run_evidence_subject_idx (subject_kind, subject_id, created_at ASC)`；kind 词表换成最终形态 `('replay','correlation','reuse','reuse_conflict','shadow','skill')`，老名 `run_evidence_kind_check` 只 `DROP IF EXISTS`、新名 `run_evidence_kind_vocab` 守卫 `ADD`（每次启动不再「删了再加」）。表数不变（九张）。
- **⑤ 判据实跑**（真库 `postgres://…:5432/tellurion_orchestration_test`）：
  - `go test ./internal/queue -run "EvidenceSubject|SkillHostWritesMergedEvidence" -count=1 -v` → `TestEvidenceSubject_SkillAndRunOneQueryEach` / `TestEvidenceSubject_OldRunRowsStayReadable` / `TestSkillHostWritesMergedEvidence` 全 `PASS`，`ok`。第一条第同一查询分别取回一条技能证据与一条回测证据、字段不串；第二条旧写法（只给 `run_id`）仍可读可查；第三条宿主收尾写的证据七项齐全、`locked_params_raw` 逐字节等于提交的锁定块。
  - `go test ./internal/queue -run "TestPrepareEvidence_RejectsBadSubject|TestPrepareEvidence_RejectsIncompleteSkillPayload"` → 全 `PASS`（主体缺失 / 只给一半 / `kind` 与 `subject_kind` 不匹配 / 技能证据带 `run_id` / 未知主体类型 ⇒ `ErrInvalidInput` 逐项点名；技能 payload 缺项、原字节被重新编码、hash 对不上同样拒收）。
  - `ORCHESTRATION_TEST_DSN=… go test ./internal/pgstore -run "PGEvidence_Subject" -count=1 -v` → `TestPGEvidence_SubjectMergeAndLegacyBackfill` / `TestPGEvidence_SubjectConstraintsInDatabase` 全 `PASS`，`ok`。前者直接 `INSERT` 一条 subject 两列为 NULL 的存量行后**重放整轮迁移**：不报错、回填成 `run/<run_id>`、仍可按主体查；后者绕过 port 直接写库：半对主体被 `run_evidence_subject_paired` 拒、未知主体被 `run_evidence_subject_kind_known` 拒、`kind=skill` 被最终词表放行。
  - `go test ./internal/httpapi -run TestGetSkillEvidenceHTTP -count=1 -v` → `PASS`（未收尾 200 空数组、证据行 `kind=skill` + `subject_kind=skill_job` + `subject_id`、无 `run_id`、七项齐全且 `locked_params_raw` 逐字节、未知 id 404 `skill_job_not_found`）。
  - 全量：`ORCHESTRATION_TEST_DSN=… go test ./... -count=1` → 全部 `ok`（`cmd/orchestrationservice` / `internal/httpapi` / `internal/pgstore` / `internal/queue` / `internal/coreskill` / `internal/parents` / `internal/replay` / `internal/plan`）。
- **⑥ 破坏验证**（临时副本 `%TEMP%\orch-break-verify-evidence`，非共享工作树，已删除）：
  - 让 `SkillHost.saveSkillEvidence` 直接 `return nil`（模拟「收尾不写证据」）⇒ `TestSkillHostWritesMergedEvidence` 红：`skill evidence rows = 0, want 1`；还原后 `ok`。
  - 把 `ADD COLUMN IF NOT EXISTS subject_kind` 改成裸 `ADD COLUMN subject_kind`（模拟「不留守卫」）⇒ 真库重放红：`pgstore: migration 27/38: 错误: 关系 "subject_kind" 的属性 "run_evidence" 已经存在 (SQLSTATE 42701)`；还原后 `ok`。
- **⑦ 行为边界**：证据写失败发生在行已 `completed` 之后——行先落终态、证据后写，写失败原样上抛给宿主 loop 记日志，**不让已跑完的行回 running**（重跑会重复建 run 的风险更大）。`GET /api/runs/skills/{id}/evidence` 与 `GET /api/runs/{id}/evidence` 两个读面都走同一张表；`subject_kind` / `subject_id` 由 `PrepareEvidence` 归一（旧写法只给 `run_id` 时自动补 `run/<run_id>`），库侧另有成对与词表约束兜底。

##### 自动触发技能执行（调度切片，2026-12-01，ADR 0006）

- **① 目标**：接台账「剩余」的下一条——自动触发技能执行（此前只能 `POST /api/runs/skills` 显式提交）。触发源先做调度（cron / 固定间隔），事件触发若设计没定义就挂起并写重开条件。
- **② 要求**：同一 (技能, 版本, 锁定参数 hash, 触发窗口) 只能入队一次（重复 tick / 重启 / 多副本靠幂等键，不靠进程内变量）；自动任务走保留低优先级车道，不抢显式提交；失败告警且不静默重试到爆；判据覆盖三 tick 一次、重启后仍不重复、显式不受影响、车道深度分开；破坏验证把键改成随机/时间戳必须红。另补：证据写失败要能查出来（至少一条告警）。
- **③ 落点**：`internal/queue/skillschedule.go`（`SkillSchedule` / `SkillScheduler` / 窗口 + 摘要键）、`skilljob.go`（`trigger_kind` / `priority` / 车道校验 / `SkillQueueDepth` / `evidence_not_stored` 告警）、`skilljob_memory.go`（分车道排序与深度）、`internal/pgstore/skilljobs.go`（列 / 领取顺序 / 深度）、`internal/queue/ddl.go`（守卫式加列 + CHECK + 分车道领取索引）、`cmd/orchestrationservice/main.go`（`-skill-schedule-file` / `-skill-schedule-tick` / `-skill-schedule-max-pending`，启动期校验 + fail-closed）、文档（ADR 0006 / ADR 索引 / db-schema / api-schema / dataflow / ARCHITECTURE / TASKS / 归档）。
- **④ 设计口径**：窗口 = `now.UTC().Truncate(interval)`；幂等键 = `sha256(技能|版本|锁定参数 hash|窗口起点)`（不含配置名：同一元组按窗口排他；摘要避免超 `MaxIdempotencyKeyLen=128`），落在既有 `skill_jobs_idempotency_key_uidx`；`trigger_kind=schedule` + `priority=-1<<20`（与影子车道同先例），领取 `priority DESC → created_at ASC → id ASC`；`QueueDepth` 分车道计数，调度车道到 `MaxScheduledPending`（默认 1）跳过本轮并记日志；入队失败 / 同键口径冲突发 `schedule_enqueue_failed` 告警。**事件触发挂起**：v2 设计没有事件源 / 事件身份 / 去重窗口，重开条件写进 ADR 0006。
- **⑤ 判据实跑**（真库 `postgres://…:5432/tellurion_orchestration_test`）：
  - `go test ./internal/queue -run "TestSkillScheduler|TestSkillHostEvidenceWriteFailureIsAlarmed|TestSkillJobInputLaneValidation|TestSkillScheduleValidation" -count=1 -v` → `TestSkillSchedulerDeduplicatesWithinWindow`（三 tick → 1/0/0；新实例同窗口 → 0；窗口前进 → 1）、`TestSkillSchedulerKeepsExplicitLaneAhead`（深度 explicit 1 / scheduled 1；显式行先被领）、`TestSkillSchedulerStopsAtScheduledLaneCap`（第二窗口 0，深度保持 1）、`TestSkillSchedulerAlarmsOnKeyConflict`（`schedule_enqueue_failed` 告警）、`TestSkillScheduleValidationFailsClosed`、`TestSkillJobInputLaneValidation`、`TestSkillHostEvidenceWriteFailureIsAlarmed`（行仍 completed、`evidence_not_stored` 告警、RunOnce 返错）全 `PASS`，`ok`。
  - `ORCHESTRATION_TEST_DSN=… go test ./internal/pgstore -run TestPGSkillScheduler -count=1 -v` → `TestPGSkillSchedulerDedupesAcrossInstances` `PASS`（每次 tick 都是新调度器实例：同窗口仍只一行；显式优先领取）。
  - `go test ./internal/httpapi -run TestGetSkillEvidenceHTTP` → `PASS`（显式提交行 `trigger_kind=explicit` / `priority=0`）。
  - 全量：`go test ./... -count=1`（真库）→ 全部 `ok`。
- **⑥ 破坏验证**（临时副本 `%TEMP%\orch-break-verify-schedule`，已删除）：把幂等键里的窗口改成 `time.Now().UnixNano()`（模拟「随机/时间戳」）⇒ `TestSkillSchedulerDeduplicatesWithinWindow` 红：`repeat tick 1 enqueued 1, want 0 (same window)`；还原后 `ok`。
- **⑦ 行为边界**：固定间隔没有日历语义（做不到「收盘后」）；不补跑错过的窗口（避免把停机翻译成补跑一堆回测）；多副本都 tick，靠唯一索引去重（多出的一次是读回既有行）；调度器不领活、不看结果，执行 / 重试 / 告警仍归 `SkillHost`。证据写失败：行已 completed，补发 `evidence_not_stored` 告警并上抛错误——「证据没写进去」不再静默消失，但也不把行退回 running。

##### 收口（2026-12-04，`I-V40.P3` ✅）

- **① 收口判据（真跑，命令与输出照抄）**：
  - `go test ./internal/queue -run 'TestSkillExecution|TestSkillHostWritesMergedEvidence|TestSkillScheduler' -count=1 -v` → `TestSkillExecution` 四子用例（`success_keeps_locked_params_verbatim` / `retryable_failure_returns_to_pending_then_succeeds` / `attempts_exhausted_fails_and_alarms` / `non_retryable_400_fails_immediately_with_code`）全 `PASS`；`TestSkillHostWritesMergedEvidence` `PASS`；`TestSkillSchedulerDeduplicatesWithinWindow` / `TestSkillSchedulerKeepsExplicitLaneAhead` / `TestSkillSchedulerStopsAtScheduledLaneCap` / `TestSkillSchedulerAlarmsOnKeyConflict` 全 `PASS`；`ok tellurion-orchestration/internal/queue 0.095s`。
  - `go test ./internal/queue -run 'TestSkill|TestReapExpiredSkillJobs|TestSkillJobInputLaneValidation|TestSkillScheduleValidation|EvidenceSubject' -count=1` → `ok`。
  - `go test ./internal/coreskill -run TestHostRetryCreatesSingleCoreRun -count=1 -v` → `PASS`（日志 `skill host: job … completed from a core replay (run core-run-1)`；假 core 两次同键，只建 1 个 run），`ok`。
  - `go test ./internal/httpapi -run 'TestSubmitSkillHTTP|TestGetSkillHTTP|TestGetSkillEvidenceHTTP' -count=1 -v` → 202 / 200 / 400 / 409 与读面 / 404 全 `PASS`，`ok`。
  - `ORCHESTRATION_TEST_DSN=postgres://postgres:postgres@127.0.0.1:5432/tellurion_orchestration_test?sslmode=disable go test ./internal/pgstore -run TestPGSkill -count=1 -v` → `TestPGSkillJobsLifecycle` / `TestPGSkillJobsIdempotency` / `TestPGSkillJobsRetryAndExhaustion` / `TestPGSkillJobsNonRetryableFailure` / `TestPGSkillJobsReapExpired` / `TestPGSkillJobsKeepsOtherLaneInvisible` / `TestPGSkillSchedulerDedupesAcrossInstances` 全 `PASS`，`ok … 1.200s`（真库，无 skip）。
  - `go build ./... && go vet ./... && go test ./... -count=1`（同一 DSN）→ 全仓 `ok`：`cmd/orchestrationservice` 与 `internal/{corelock,coreskill,correlation,httpapi,parents,pgstore,plan,queue,replay}` 全绿。
- **② 结论**：判据全绿，**未发现真缺口**；本单不改代码，`internal/queue/evidence.go` 的 `I-V43.P5` B3 未触碰。
- **③ 破坏验证**（临时副本 `%TEMP%\orch-break-verify-skill-closeout`，非共享工作树，已删除）：
  - `internal/queue/skilljob_memory.go` 的 `RetrySkill` 耗尽分支改成 `if false && row.Attempts >= row.MaxAttempts`（模拟「重试到预算也不落 failed」）⇒ `TestSkillExecution/attempts_exhausted_fails_and_alarms` 红：`status/failure_kind = pending/, want failed/attempts_exhausted`；还原后同命令 `ok`。
  - `internal/queue/skilljob.go` 的 `RunOnce` 把耗尽告警改成 `return true, nil`（模拟「耗尽不告警」）⇒ 同一子用例红：`alarm events = 0, want 1`；还原后同命令 `ok`。
- **④ 台账处置**：活跃层 `docs/TASKS.md` 只留「自 `ORCH-V2-P2D-SKILL-EXEC` 拆出的后续另立单」三条（事件触发 ⏸ 重开条件 / `I-V43.P2` / core 同步腿幂等落库）；`docs/ARCHITECTURE.md` §10 的「`E-V40-3` 宿主腿当前 ⏸」改为已落。

---

## 2026-12-15 收口

#### ORCH-TEST-PROMOTION-REVIEW-RED ✅ 2026-12-15

> **原文（2026-12-14 登记既有红）**
>
> **现象**：`go test ./internal/httpapi -run TestPromotionReviewEndpoint -count=1` 在 `main` 的 `a28f64f` 上就红（`promotion_test.go:119`：有限期例外场景拿到 409 `role_separation_violation`，用例期望放行）。**不是**（ADR-054 D5 追踪接线）引入的：同一用例在未改动的 HEAD 副本里以同样报文失败。
> **影响**：本仓全量 `go test ./...` 因此为红；`gofmt` / `go build` / `go vet` 与其余用例不受影响。
> **下一步**：定位 `role separation` 的「有限期例外」判定（`internal/httpapi/promotion_test.go` 用例与对应服务端校验），判断是校验漏读 `reason`+`expires_at`，还是用例的载荷已经和实现漂移；修完后把本条移入归档。

> **收口记录（2026-12-15，测试腿 commit `54a8127`，PR #1 merge `7047025`）**
>
> - **判定**：用例期望过期，**不是实现漂移**（实现与契约一致，未改生产代码）。
> - **根因**：`TestPromotionReviewEndpoint` 的例外到期时刻是死日历日（未过期 `2026-12-14` / 过期 `2026-12-01`），按写用例当天（2026-12-07）的墙上时钟挑的；而到期判定在服务层走真实时钟——`internal/httpapi/api.go` 装配 `promotion.New` 时未注入 `Deps.Now`，`nil ⇒ time.Now`（`internal/promotion/service.go` 的 `New`）；用例注入的 `clock`（`baseTime = 2026-10-23`）只落账本 store 的 `created_at`，管不到 `RoleException.valid` 的 `now.Before(expires)`。到 2026-12-15，`2026-12-14` 已成过去 ⇒ 未过期场景被打成 409。
> - **为什么不修实现**：`RoleException.valid`（reason 非空 + `expires_at` 可解析 + 未到期）与 `internal/promotion/errors.go`、契约注释同口径；`internal/promotion` 的 `TestRoleSeparationExceptionLimitedWindow` 用注入的固定钟（`baseTime = 2026-12-07`）把「未过期放行 + 留痕」与「过期即拒」两向都钉住且一直绿。生产语义「过期即拒」是对的，HTTP 腿缺的只是确定性的例外时刻。
> - **原期望错在哪**：隐含「注入的 fake clock 也管到期判定」，但装配没有把时钟传给 `promotion.New`（也不该为此在本单扩一个服务端时钟 Option）；且死写日历日必然在到期日之后翻面。**新期望依据**：`now+24h` 必未过期（201）、`now-24h` 必已过期（409），语义不变、不再随日期腐烂。
> - **改动**：仅 `internal/httpapi/promotion_test.go`（+10/−6）：两处例外时刻改为相对当前时间；同时删除修前「构造后 `_ = excepted` 丢弃」的死载荷（同一过期日期在文件里的第二份副本）。生产代码 / 契约 / 其他用例未动。
> - **判据实跑**：`go test ./internal/httpapi -run TestPromotion -count=1 -v` → `TestPromotionReviewEndpoint` / `TestPromotionTransitionEndpoint` / `TestPromotionViewEndpoint` / `TestPromotionRoutesUnwired` 全 `PASS`，`ok 0.021s`；`gofmt -l .` 无输出；`go build ./...` 与 `go vet ./...` 均 EXIT=0；`go test ./... -count=1 -coverprofile=coverage.out` 全包 `ok`（无 FAIL），`go tool cover -func` 的 `total` = **56.9%** ≥ 覆盖率门 **51%**。
> - **环境注记**：本机无 `ORCHESTRATION_TEST_DSN` ⇒ 64 条库侧用例 SKIP、`internal/pgstore` 仅 1.1%（CI 带 `postgres:16` service，真库 total 只会更高）；本机无 gcc/CGO ⇒ `-race` 腿未在本地执行。
> - **破坏验证**（改完立即还原，工作树只留测试文件一处 diff）：把 `RoleException.valid` 的到期判定改成恒 `true` ⇒ `过期例外 = 201` 红（期望 409 `role_separation_violation`）；原始红（`now` 越过 `2026-12-14`）⇒ `有限期例外 = 409` 红。两侧判据都被咬住。
> - **边界与后续**：不改 `internal/promotion` 的到期语义与装配——「clock 注入面是否该从 store 扩到 httpapi 服务」属另立单，本单不动；无表 / 接口 / 链路变更，故未改 `db-schema.md` / `api-schema.md` / `dataflow.md`。
>
> **2026-12-18 复核（三方会议测试前 P0 复核；只改文档，零代码）**
>
> - **复现结果**：当前 `main` 上无法复现红——`go test ./internal/httpapi -run TestPromotion -count=1 -v` 4/4 PASS；`go test ./... -count=1` 全包 `ok`（无 FAIL）；`gofmt -l .` 无输出；`go vet ./...` EXIT=0；`go test ./internal/repoguard -count=1` PASS；覆盖率 `total 57.5%` ≥ 门 51%。
> - **根因已消**：2026-12-15 测试腿（`54a8127`，PR #1 merge `7047025`）已把两处例外时刻从死日历日改为 `now±24h`，本次复核确认当前树仍为该实现；原文/索引里旧记的 `4a17e60` 为笔误，已按实际合并提交订正为 `54a8127`。
> - **破坏验证（改完立即还原，工作树只留文档 diff）**：① `RoleException.valid` 到期判定改 `now.Before(expires) || true` ⇒ `TestPromotionReviewEndpoint` 过期例外子用例红（201，期望 409 `role_separation_violation`）且 `TestRoleSeparationExceptionLimitedWindow` 红（「过期例外应拒」）；② HTTP 用例例外时刻回退死日期 `2026-12-14` / `2026-12-01` ⇒ `TestPromotionReviewEndpoint` 有限期例外子用例红（409，期望 201），与 2026-12-14 原文现象一致。两侧判据均有效，还原后复绿。
> - **结论**：该红已收口、当前无需代码变更；同批订正 2026-12-16 `ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX` 记录里「除既有登记红…外全 ok」的残留旧口径。

#### ORCH-V2-V43-P5-REPORT-EVIDENCE ✅ 2026-12-15

> **原文（2026-12-01 立单，状态 ⏸：B1/B2 已落、B3 待做）**


> 来源：`tellurion:docs/design` §1 `I-V43.P5` + §3 `E-V43-1`；裁决见 [ADR 0007](adr/0007-evidence-assembly-ownership.md)。同批改动：analytics `ShadowDeltaReport.BuildComparisonEvidence`（`tellurion-analytics:internal/analysis/shadow_evidence.go`）；契约 `tellurion-contracts:evidence/`（`v0.18.0`）。

- **① 目标**：让「影子比完了吗、几条指标没过」「样本外过没过」在证据账本里有**结论**，而不只是提交坐标；B2 起由本仓按类给三态成品，core 只消费。
- **② 上下文（实测，2026-12-01）**：旧 `kind=shadow` 只有 `candidate_run_id` / `baseline_run_id` / 两个 hash；`oos` 根本没有 kind，core 的 `POST /api/walkforward` 只回响应不落库；`oos_report_ref` 是 `orch://evidence/oos/...` 这种**不可解析的裸 ref**（kind 白名单无 oos）。调查件：`tellurion:reports/v2/E-V43-1/evidence-surface-survey.md`。
- **③ 要求（B1 已落）**：
  1. 新增 `kind=shadow_comparison`（`queue/evidence.go`）：候/基身份 + `report_ref`（必须 `scheme://`）+ `report_hash` + `complete`（必须 true）+ `basis`（out_of_sample / in_sample）+ `metrics_total` / `metrics_failed`（`0 ≤ failed ≤ total`，`total > 0`）；
  2. 新增 `kind=oos`：`report_ref` + `report_hash` + `completed`（必须 true）+ `passed` + `windows` / `isolation_gap_days` / `train_days` / `test_days` / `step_days`（五者必须为正）；
  3. 写入口 `POST /api/runs/jobs/{id}/shadow-comparison` 与 `POST /api/runs/jobs/{id}/oos-evidence`（201 新建 / 200 幂等 / 400 半成品，错误点名缺项）；只接受这两种 kind，replay/shadow 等仍走各自专用路径；
  4. `RecordReportEvidence` 先本进程校验再落库，同 kind 同规范载荷幂等。
  5. **B2（2026-12-01 已落）**：两类载荷与证据包三态收口到 `tellurion-contracts v0.18.0`（`evidence/` 包），本仓的两个 `validate*` 改为解码契约类型后调 `Validate`，写入口直接解码契约类型；新增读面 `GET /api/runs/{id}/evidence-pack` —— 逐类 `present` / `absent` / `unavailable`，任一 `unavailable` ⇒ **整体 503 `evidence_unavailable`**，**禁止** 200 + 空数组；只覆盖账本拥有的两类（`strategy_identity` / `v1_elements` 归 core 合并，不冒充 `absent`）。
- **④ 约束与非目标**：不改 `run.run_evidence` 表结构（不建表、不改列，只加 kind 与载荷校验，与 ADR 0002/0005 同口径）；不解释业务结论（`passed` / `basis` 原样存）；B2 已落三态读面但**不改 core**（B3 才轮到）。
- **⑤ 验收**：`go test ./internal/queue -run "TestRecordReportEvidence|TestEvidencePack" -v`、`go test ./internal/httpapi -run "TestReportEvidenceEndpoints|TestEvidencePack" -v` 真跑；analytics 侧 `go test ./internal/analysis -run TestBuildComparisonEvidence -v`。
  破坏验证（独立 worktree，还原后复绿）：`complete=false` 放行 ⇒ `complete=false` 子用例红；去掉可寻址校验 ⇒ `裸 report_ref` 红；OOS 正数校验短路 ⇒ `隔离带为 0`/`折数为 0` 红；analytics 去掉完整性闸 ⇒ `不完整报告不得构造成证据` 红；analytics 去掉契约自检 ⇒ `裸 ref` 红。
  **B2 破坏验证**：`absent` 渲染成 `unavailable` ⇒ `TestEvidencePack_AbsentIsAbsentNotUnavailable` 红（503）；`unavailable` 降级成 200 + 空数组 ⇒ `TestEvidencePack_LedgerDownIs503NotAbsent` 红（200 / `items:null`）；账本连不上时返回 `absent` ⇒ 同一用例与 `TestEvidencePack_HalfReadRowIsUnavailable` 红。
- **已落（2026-12-15，B1 落库面缺口）**：B1/C3 的三条报告类证据**写入口**此前未在 `internal/httpapi/policy.go` 的策略表登记——生产（有 `JWT_SECRET`）下闸恒 fail-closed `403 forbidden`，任何生产者都写不进账本，core 的消费侧只能永远读到 `absent`（证据链断在落库，不是断在消费端）。补齐 `POST /api/runs/jobs/{id}/shadow-comparison`、`POST /api/runs/jobs/{id}/oos-evidence`、`POST /api/research/trials/{trial_id}/oos-evidence` 三条 `service` 条目 + `g2_test.go` 路由普查三行（装配 `WithResearchOOS` 让第三条真实注册），新增 `TestReportEvidenceEndpointsRequireServiceRole`（无凭证 401 / viewer 403 / service 201）；`api-schema.md` §6 的 56 → 59。**B3（core `champion_stage_source` 消费 + core walkforward 产 OOS 证据）仍待做，落点在 core 仓，本仓无缺口。**
- **⑥ 边界**：B2 已落；B3 = core `champion_stage_source` 消费（`absent` 进 missing、`unavailable` 透传 503，不许降级成「没证据」更不许放行）。生产者接线：analytics 报告 → 调本仓端点（尚未接线，报告目前只能由持有方手工投递）；core 的 walkforward → `oos-evidence`（属 B3 的 core 改动）。
- **重开条件**：① 开始 B3（core 消费）；② analytics/strategy 任一侧要求新增报告类 kind（如 `refinement`）；③ 发现 analytics 与 orch 的载荷键再次漂移（那时先改契约，不许在任一侧补键）。

> **收口记录（2026-12-15，B3 落点 core，本仓零代码改动）**
>
> - **B3 判据（core 实跑）**：`CORE-V2-V43-P5-REPORT-EVIDENCE` ✅ 2026-12-15 —— `POST /api/walkforward` 按可选 `evidence` 锚点写 `kind=oos` 结论入账本（`cmd/analysis/walkforward_evidence.go`），响应带 `oos_evidence` 三态（`present` / `not_evaluated` / `unavailable`）；消费侧 `champion_evidence.go` / `champion_stage_source.go` 的 `absent` 进 missing、`unavailable` 透传 503。core 判据：`go test ./cmd/analysis/ -run 'TestOOSEvidence|TestPublishWalkForwardOOSEvidence|TestWalkForwardHandlerOOSEvidence|TestWriteWalkForwardReport' -count=1` 新增 12 条顶层用例全绿 + 三条破坏验证复红后逐字节还原。
> - **merge 证据**：core PR #18「feat(walkforward): B3 把样本外结论写入编排证据账本」，`merged=true`、merge commit `1a5535b`（2026-12-15T12:21:44Z）。
> - **本仓腿**：B1 三条写入口（`shadow-comparison` / `oos-evidence` / `research trials oos-evidence`）与 B2 证据包三态读面此前已落；2026-12-15 补齐的 `service` 策略表条目与路由普查不因本条回退。
> - **重开条件**：① 已满足并关闭；② 未出现新的报告类 kind 需求；③ 载荷键未再漂移。

---

## 2026-12-16 台账瘦身归档

> 来源：2026-12-16 台账瘦身（docs-governance）。本批只改台账，零业务代码、零 DDL、不改 contracts；
> 以下分节与条目自 `docs/TASKS.md` 逐字搬运，未改写、未重算证据；标题上方补 `<a id="<ID>">` 锚。

<a id="ORCH-V27-WFA-SPLIT-SINGLE-SOURCE"></a>

#### `ORCH-V27-WFA-SPLIT-SINGLE-SOURCE` ✅ 完成（2026-12-15，方案 B：切窗单一来源归 core）

> **来源**：2026-12-01 异步 walk-forward 端到端真跑（父作业 `a634a204…`）发现 orchestration 与 core 各有一份切窗实现，`purge_days>0` 时折边界必然分叉（orchestration 把隔离带全压在测试段前、core 从训练段尾部切 purge），父作业只能 500 `window_lock_mismatch`。已按裁决「以 core 语义为准」对齐 orchestration，并在两仓各加同一份 `testdata/window_parity.json` 对拍基准。
>
> **裁决（方案 B）**：切窗算法**只有一份**——在 core；编排改为从 core 签发的 `OOSLock.Folds` 派生 children，删除本地 `SplitWindows`。不新增出网依赖（复用已有的 `CORE_BACKTEST_URL` / `POST /api/walkforward/window-lock`）、不碰 `tellurion-contracts`（wire 形状不变）。
>
> **落点**：
> - `internal/plan`：删除 `SplitWindows` 与 `normalizeCalendar`；`ExpandWalkForward(base,cfg,days)` → `ExpandWalkForwardWindows(base, windows)`、`BuildWalkForwardPlan` → `BuildWalkForwardPlanWindows(base, windows)`（只搬运已锁定的折，不做日历推算）。`Normalize` / 默认值解析保留（签发前把 nil 折成生效值）。
> - `internal/parents`：`SubmitWalkForward` 改为「先签发拿折 → `windowsFromFolds` → 由折展开 children → 落库入队」；`lockWindows`+`coversWindows`（本地切窗对账）删除，新增 `signWindowLock`（只分档 4xx/不可用）与 `windowsFromFolds`（折集自洽校验：折号连续 / 四个 `YYYY-MM-DD` / `train_start <= train_end < test_start <= test_end`）。`ErrWindowLockMismatch` 语义改为「签发折集不自洽、无法展开」，HTTP 仍映射 500 `window_lock_mismatch`。
> - `internal/httpapi`：错误映射注释同步；`docs/api-schema.md` / `docs/dataflow.md` / `docs/ARCHITECTURE.md` 同步。
>
> **复验（开工前，当前 main）**：agent C2 记录的「purge>0 仍 500 窗口锁不覆盖」**不复现**——`go test ./internal/plan -run 'TestWindowParityWithCore|TestSplitWindows|TestExpandWalkForward'` 全 PASS（`purge_gt_zero` 折边界 = `2025-01-02..2025-01-06 / test 2025-01-10..2025-01-14`）；`go test ./internal/parents ./internal/httpapi -run 'TestSubmitWalkForward|TestSubmitParent'` 全 PASS；全仓 `go build ./...` / `go test ./...` 全绿。与旧记录（本文件 L173）一致。
>
> **判据（实跑，本机无 `ORCHESTRATION_TEST_DSN`）**：`go build ./...` / `go vet ./...` / `gofmt -l .`（空）/ `go test ./... -count=1` 全绿；覆盖率 `go tool cover -func` total **56.8% ≥ 门 51%**；`go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` **0 finding**。新增 `TestSubmitWalkForwardDerivesChildrenFromCoreFolds`（children 日期逐字来自 core 折，与日历无关）；`TestWindowParityWithCore` 改写为「把权威折向量展开成 children，日期逐字节等于折边界」；`TestSubmitWalkForwardFailClosed/mismatch` 改为注入不自洽折集仍触发 `ErrWindowLockMismatch`；三态窗口 / 折数 / 幂等重放用例保持绿。**未跑 `-race`**：本机无 gcc（`-race requires cgo`），由 CI 覆盖。
>
> **commit / PR**：[PR #7](https://github.com/rx-dev-s/tellurion-orchestration/pull/7)；实现 commit `abb6b1b`（合入 `main`）。
>
> **跨仓注记**：`internal/plan/testdata/window_parity.json` 的 `calendar` / `cases` / `folds` **保持与 core 侧副本一致**（未改任何折边界）；仅把本仓副本的 `note` 文案更新为「折向量/单一来源」。core 侧无需改动即可继续用其副本做切窗对拍。

#### 2026-12-01 v2 实现设计任务单（`V-24` / `V-25` / `V-40`）

> 来源：`tellurion-docs:docs/design/v2-0-implementation-design.md` §V-24 `I-V24.P6`、§V-25 `I-V25.P4`、§V-40 `I-V40.P3`（落点在 orch 的三条）。
>
> - `ORCH-V2-P1D-GRID-BUDGET`（`I-V24.P6`）✅ 2026-12-01：原文、施工记录、判据输出与破坏验证在 [`archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)。
> - `ORCH-V2-P2B-SHADOW-JOB`（`I-V25.P4`）✅ 2026-12-01：同上（显式提交才生成影子任务；**不做**自动影子，开关仍关）。
> - `ORCH-V2-P2D-SKILL-EXEC`（`I-V40.P3`）✅ 2026-12-04：技能车道全套判据真跑全绿、破坏验证真做真还原；原文 / 施工记录 / 判据输出与收口记录在 [`archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)。


#### 自 `ORCH-V2-P2D-SKILL-EXEC` 拆出的后续另立单（2026-12-04 收口）

> 技能宿主执行（`I-V40.P3`）已 ✅ 2026-12-04：技能车道全套判据真跑全绿、破坏验证真做真还原；收口记录与判据输出在 [`archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)，设计取向与代价见 [`adr/0005`](adr/0005-skill-host-execution.md) 与 [`adr/0006`](adr/0006-skill-schedule-triggers.md)。下面三条**不在本单**：第一条已于 2026-12-15 按已确认口径 ❌ 关闭（不做自动触发，由调用方带幂等键走显式提交）；第二条 `I-V43.P2` 于 2026-12-16 复核后 **⏸ 挂起**（无参数包身份与判定口径，不立单，重开条件见该条）；第三条归属 core，本仓不代做。

- **`ORCH-V2-SKILL-EVENT-TRIGGER-CLOSE` ｜ 事件触发技能（门禁 / 外部事件）** ❌ 关闭（2026-12-15，不做；由外部显式提交替代）
  - **已确认口径**：**不做事件触发自动起技能**。事件侧由调用方在事件发生时**带幂等键**走既有 `POST /api/runs/skills` 显式提交（`trigger_kind=explicit`、主车道优先级 `0`，两维由提交面填、不接受调用方指定）；**幂等键责任在调用方**，本仓**不校验事件身份**、不建事件源、不加 `trigger_kind=event`（词表仍只有 `internal/queue/skilljob.go` 的 `explicit` / `schedule` 两值），DDL / schema / 代码零变更。
  - **关闭理由**：① v2 设计没有定义事件源与投递语义，也没有事件身份与去重窗口——ADR 0006「挂起与重开条件」那三件事至今没给，本仓不发明触发语义；② V3 已用「**触发只产证据**」覆盖这条车道：`ORCH-V3-M3C-REVALIDATION` 的八类再验证触发只产 `revalidation_trigger` 证据坐标、永不携带 `to`、永不调迁移写入面，触发不再等于「起一次执行」；③ 入口已够用：调度触发（`SkillScheduler`，固定间隔窗口 + 键去重）与显式提交两条入口并存，事件方缺的只是「自己算一个键再 POST」这一步。
  - **运维约定（外部替代做法）**：
    - **事件发生 ⇒ 调用方算键再 POST**：键由调用方合成，必须表达「同一事件的同一次处理」；重复投递（at-least-once 平台）靠 `run.skill_jobs.idempotency_key` 唯一索引收敛成同一行（返回既有行，不重跑），**本仓不替调用方去重事件**——键丢了就会多建 run。
    - **同键不同载荷 ⇒ 409**：同键但 `skill_name` / `skill_version` / `locked_params` / `backtest` 任一不同，本仓按身份漂移响亮拒绝（`ErrIdempotencyConflict` ⇒ HTTP 409 `idempotency_conflict`，技能行 `EnqueueSkill` 另比锁定参数 hash 与触发两维），**不**当成两次执行、不静默改成新键。
    - **事件身份不留列**：本仓 `run.skill_jobs` 没有事件坐标列，需追溯时靠 `submitted_by`（调用方身份）+ 调用方自己的键与日志；要留事件原文请走 `run.run_evidence`（技能证据 `kind=skill`）或调用方账本，**不**在本仓加列。
    - **失败与告警照旧**：显式提交走既有 `max_attempts` + `SkillAlarm`（不静默重试到爆），收尾后证据落 `kind=skill`；调度车道的深度上限与跳过日志只对 `schedule` 行生效，与本替代做法无关。
  - **重开条件**：另立单，且需同时给出「谁变了」——① `tellurion-docs` 补出事件源 / 投递语义 / 事件身份（去重键）/ 门禁结论→技能的映射；② 说明现有「调用方带键显式提交」为何不够（例如要求本仓代管事件订阅或跨调用方去重）。缺任一条就维持外部替代，不开工。

#### 2026-12-08 V3.0 M3 编排三单（已授权施工）

> 来源：`tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4 / §7 / §8 / §9（T2 / T10 / T13 编排腿）；用户 2026-12-08 授权 M3（D-1 控制面归本仓、D-7 不扩 bundle v1）。三单可分别收口，但段门按 M3a → M3b → M3c 顺序。

<a id="ORCH-V3-M3A-DUAL-RUN-CONTROL"></a>

##### `ORCH-V3-M3A-DUAL-RUN-CONTROL` ｜ 双跑控制面与权威切换记录 [P0] ✅

- **① 目标**：新增双跑控制面（spec / 日账 / 权威切换记录）与读面，候选链输出与权威链读面隔离；切换只写记录，不自动执行（设计 §4.1、§7、§8.1–8.2）。
- **已落（2026-12-08，单提交）**：
  - 契约 pin `tellurion-contracts` → **`v0.29.0`**（`dualrun` 形状 T1 冻结版；无 `replace` / 无 `go.work`）。
  - DDL（`internal/queue/ddl.go`）：`run.dual_run_specs`（PK `dual_run_id` + `spec_json` + `spec_hash` UNIQUE + 物化五态 `state` / `state_reason`，**spec 字段只追加**）、`run.dual_run_days`（PK `(dual_run_id, trading_day)` = 同日幂等键；两链分列）+ 索引、`run.authority_switches`（append-only；库侧三条 CHECK：`from <> to` / `rollback_to = from_freeze_id` / `approver NOT LIKE 'agent:%'`）+ 两条索引。`run_evidence` 词表**只加** `dual_run_diff`（`actual_vs_expected` / `revalidation_trigger` 留给 M3b / M3c，见 ③ 的口径收窄）；`ddl_test.go` 白名单断言同批加宽。
  - 新包 `internal/dualrun`（service + `Store` 接口 + 内存实现 + 11 个具名错误）；`internal/pgstore/dualrun.go`（`DualRun`）与 `internal/httpapi/dualrun.go`（八条路由，全部 `service` 角色，已进 `policy.go` 与 `g2_test.go` 的路由普查）；`cmd/orchestrationservice` 恒装配（`store.DualRun()`）。
  - 状态机：`registered → running → completed`；候选链当日 `failed` ⇒ `stopped(candidate_failed: day=… reason=…)`，**旧链日账与读面不改不删**；旧链当日非 ok ⇒ `aborted(authority_unavailable: …)`；人工 ⇒ `aborted(manual: …)`，reason 必填。`stopped` 后不再收日账。
  - 读面隔离：`GET /api/dual-runs/{id}` 只含 `authority_chain`；`GET /api/dual-runs/{id}/chains/candidate` 逐行 `authority:"candidate"`。
  - 切换准入（`SubmitSwitch`，写完之后**什么都不触发**）：人类批准人（`agent:` 拒）、spec `completed`、`from` = 当前权威 / `to` = 本轮候选 / `from_freeze_id` = 旧链冻结点、最后一日结论 ∈ {`consistent`, `inconsistent_attributed`}、该双跑尚无裁决。
  - 用例：`internal/dualrun/service_test.go`（注册校验 / 同日幂等 / 候选失败隔离 / 读面隔离 / `TestDualRunCompletionDoesNotSwitch` / `TestAuthoritySwitchRequiresHumanApproval` / `TestCandidateFailureDoesNotAffectAuthority` / 越窗与窗口未走完 / abort 守卫 / spec 冲突）、`internal/httpapi/dualrun_test.go`（4 条 wire 面）、`internal/pgstore/dualrun_test.go`（真库：往返 / 幂等 / CAS / 库侧约束 / 迁移幂等）。
  - 破坏验证 3 条（独立 worktree）：候选混入权威读面 → 隔离用例红；双跑完成自动写 switch → `TestDualRunCompletionDoesNotSwitch` 红；去掉 `ON CONFLICT`/幂等读回 → 幂等用例红；三条均还原后复绿。
- **⚠️ 已知边界（如实登记）**：`complete` 目前只判「日账非空 + 最后一行 = `window_end` + 无越窗行」，**不判窗口内逐日缺口**——缺口检测依赖交易日历（owner = data 仓 `GET /api/v1/trading/calendar`），本单未接；重开条件 = 双跑 worker（core T3）落地时接日历，一并补「窗口内每个交易日都有行」的判据。
- **口径收窄（相对 ③ 原文）**：本单只加 `dual_run_diff` 一个 kind；`actual_vs_expected` / `revalidation_trigger` 属 M3b / M3c 的写入面，提前进词表会让存量库在重放时把中间态当成最终形态（见 `ddl.go` 注释）。
- **② 上下文**：M2 已有 `internal/forwardpaper`（`run.forward_paper_specs` / `forward_paper_runs`）与 `run.run_evidence`（`internal/queue/ddl.go:190`，kind 白名单在 `:264` 起）；DDL 唯一入口 `internal/queue/ddl.go`；候选链执行归 core（`cmd/paperday`）。
- **③ 要求**：① 追加幂等 DDL：`run.dual_run_specs`（`dual_run_id` 主键，`spec_json + spec_hash`）、`run.dual_run_days`（`(dual_run_id, trading_day)` 主键，append-only，重复触发幂等返回既有行）、`run.authority_switches`（append-only）；② `run_evidence` kind 白名单加 `dual_run_diff` / `actual_vs_expected` / `revalidation_trigger`（同批改 `internal/queue/ddl_test.go`）；③ 路由与服务：注册 / 启动 / 日账上报 / 读面 / switch 提交；`switch` 需人类批准、校验 `dual_run_id` 已完成且结论为 `consistent` 或 `inconsistent_attributed`、`rollback_to == from_freeze_id`；④ 候选链失败只标 `stopped(candidate_failed)`，旧链读面不受影响；⑤ 默认读面只读权威链，候选输出必须标 `authority=candidate`。
- **④ 约束与非目标**：不重算 core 指标；不建第二本账（日账只追加）；双跑完成事件**不得**写 switch（D-2）；不自动改策略状态；不写 `risk.*`。
- **⑤ 验收**：`go build ./...` / `go vet ./...` / `gofmt -l .` 空 / `go test ./... -count=1 -p 1` 全绿；真库腿 `TEST_DATABASE_DSN=…tellurion_orch_m3_test` 实跑迁移幂等与三类行；`TestDualRunCompletionDoesNotSwitch`、`TestAuthoritySwitchRequiresHumanApproval`、`TestCandidateFailureDoesNotAffectAuthority`。破坏验证 3 条（候选混入权威读面 / 双跑完成自动切换 / 同日写两行），独立 worktree 真做。
- **⑥ 边界**：控制面与读面在本仓；执行与对比归 core；报告归 analytics；契约形状 pin 待 `CT-V3-M3-DUALRUN-SHAPES` 发 tag 后升级。

<a id="ORCH-V3-M3B-MONITOR-SCHEDULE"></a>

##### `ORCH-V3-M3B-MONITOR-SCHEDULE` ｜ 五维监控调度接线 [P1] ✅ 2026-12-08（`a1ff08f`）

- **① 目标**：按日 / 按窗口触发五维实际 vs 预期快照，证据写既有 `run.run_evidence`，读不到输入落 `unavailable`（设计 §4.2、§9.2 T10）。
- **已落（2026-12-08，实现 `a1ff08f` + 收口本笔）**：
  - 契约 pin `tellurion-contracts` → **`v0.30.0`**（`monitor` 形状 + `ParseActualVsExpected`；无 `replace` / 无 `go.work`）。
  - DDL（`internal/queue/ddl.go`，**只改幂等约束替换块**，不动历史 `CREATE TABLE` 文本）：`run_evidence` kind 词表加 `actual_vs_expected`；**主体词表加 `definition`**（`subject_id=definition_hash`、`run_id` 为空）——与 kind 同一条存量库盲区，替换块先 `pg_get_constraintdef` 读定义、缺 `'definition'` 才 `DROP CONSTRAINT IF EXISTS`，再由守卫 `ADD` 成三值版。`internal/queue/ddl_test.go` 与 `internal/pgstore/dualrun_test.go` 的「尚未入词表」断言**反转为「已在词表」**，并保留 `revalidation_trigger` **不得**提前进词表的反证腿。`revalidation_trigger` 仍留 M3c。
  - 证据 kind：`EvidenceKindActualVsExpected` + `SubjectKindDefinition`（`internal/queue/evidence.go`）；载荷形状与校验在 `internal/queue/evidence_monitor.go`（`snapshot_id` 32 hex / `content_hash`·`definition_hash` 64 hex / 周期规范且不反向 / `coverage` 三值 / `dimensions` **恰好 5 条按 name 升序** / `coverage=unavailable` 必带 `reason` / `report_ref`+`report_hash` 同生共死且 ref 可寻址）。**不新增证据表**。
  - 新包 `internal/monitor`（分层照 `internal/dualrun`）：
    - `service.go`：`Report(ctx, Target)` —— 校验 target（`forwardpaper.Spec.Validate` → `dualrun.Tolerance.Validate` → 周期 → 报告坐标）→ **先查幂等键** → 调 core → `monitor.ParseActualVsExpected` 复核 + 定义/周期一致性 → 折摘要落账；`Lookup` 按 `(definition_hash, period_start, period_end)` 回读。
    - 幂等键 = `(definition_hash, period_start, period_end)`，**不含时钟 / 随机数**；命中即返回既有证据（`created:false`）、**不调 core、不写第二行**。
    - `scheduler.go`：`MonitorSchedule`（`name` / `definition_hash` / `paper_id` / `spec` / **内联** `tolerance` / `window`（`daily` 或 `explicit`+`start`/`end`）/ `interval_seconds` / `enabled`）+ `Tick` / `Run`；注入时钟；逐条失败 `OnError` + 日志 + `Tick` 返回值（不吞）。
    - `reporter_http.go`：`HTTPReporter` 打 `POST {CORE_PAPER_URL}/api/paper/actual-vs-expected`（60s 超时；5xx/传输 ⇒ `ErrReporterUnavailable`，4xx ⇒ `ErrReporterRejected`，错误体截一行）。
    - `memory.go`：`MemoryEvidence`（走 `queue.PrepareEvidence` 同口径校验）。
  - HTTP（`internal/httpapi/monitor.go`）：`POST /api/monitor/actual-vs-expected`（201 新建 / 200 幂等读回）与 `GET /api/monitor/actual-vs-expected?definition_hash=&period_start=&period_end=`（200 / 404 `monitor_snapshot_not_found`）；`policy.go` 角色白名单（POST `trader`/`admin`/`service`，GET 再加 `viewer`），`AuthStatus` 由 `all-endpoints-service` 改名 **`all-endpoints-authenticated`**（仍然全量要凭证），路由普查 `g2_test.go` 同步（52 → 54 条）。
  - 装配（`cmd/orchestrationservice`）：`-monitor-schedule-file`（`MONITOR_SCHEDULE_FILE`）+ `-monitor-tick`（默认 1m），复用 `CORE_PAPER_URL`；**默认关闭**（不配文件不启动，既有行为不变）；配了文件但无 `CORE_PAPER_URL` ⇒ **拒绝启动**；`Reporter` 缺省时 POST 503 `monitor_reporter_unwired`、GET 照常。
  - 文档同批：`docs/db-schema.md`（kind / 主体词表）、`docs/dataflow.md` §14（调度 → core → 证据摘要 + 三态表）、`docs/api-schema.md` §15（两条端点 / 请求响应 / 错误码）+ §2 七个新码 + §6 鉴权现状、`docs/ARCHITECTURE.md` §10.5、`AGENTS.md` pin 账。
- **⚠️ 已知边界（如实登记）**：
  1. **并发首写**（2026-12-16 已由 `ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX` 消除：库侧部分唯一索引 + 撞键回读既有行）：~~两个 Report 同时都没看到既有行时理论上可各写一行（幂等键只在应用层查重）。治它要另立「证据唯一索引」（改表约束，本单非目标）。~~
  2. **`window=daily` 用 UTC 日期**：不接交易日历（owner = data 仓），非交易日 tick 仍会触发一次，由 core 如实回 `unavailable` / `absent`（**不**在本仓猜「今天不该跑」）。
  3. **幂等读回不带快照全量**：`created=false` 时 `snapshot` 为 null、只回摘要（本仓不存快照副本，D-7）。
- **② 上下文**：core 提供成对计算与只读端点（`CORE-V3-M3B-ACTUAL-EXPECTED`）；调度复用既有调度，不新增出网 / 超时语义；analytics 出内容寻址报告（`ANA-V3-M3B-FIVE-DIM-REPORT`）。
- **③ 要求**：① 复用既有调度按日 / 窗口触发；② 同 `(definition_hash, period_start, period_end)` 幂等；③ 证据写 `run.run_evidence(kind=actual_vs_expected)`，不建第二张证据表；④ 读不到或 core 5xx ⇒ 该维 `unavailable` 并带 reason，不得当 `absent` 或 0。
- **④ 约束与非目标**：不算指标、不做归因（归 analytics）；不新增第二本账；不改 core 计算。
- **⑤ 验收**：`go build ./...` / `go vet ./...` / `gofmt -l .` 空 / `go test ./... -count=1 -p 1` 全绿（本机带 `ORCHESTRATION_TEST_DSN` 实跑亦全绿）；真库腿 `internal/pgstore/monitor_test.go`（词表含 `actual_vs_expected` / 主体含 `definition`、重复 `Report` 只一行、`ListEvidenceBySubject` 与 `Lookup` 可读回）。破坏验证 2 条（独立 worktree）：M1 调度失败吞掉 ⇒ `TestSchedulerSurfacesPerScheduleFailures` 红；M2 去掉幂等读回 ⇒ `TestReportRecordsEvidenceOncePerPeriod` + `TestSchedulerRepeatedTickIsIdempotent` 红；两条均还原后复绿。
- **⑥ 边界**：调度与入账在本仓；计算归 core；报告归 analytics。**不做任何状态迁移**（不碰 `dual_run_specs.state`、不写 promotion / `authority_switches`）。

<a id="ORCH-V3-M3C-REVALIDATION"></a>

##### `ORCH-V3-M3C-REVALIDATION` ｜ 再验证触发评估器（八类）[P1] ✅ 2026-12-08

- **① 目标**：实现八类再验证触发评估，只产 `revalidation_trigger` 事件与证据坐标，不自动改状态（设计 §4.3、§8.4；D-5）。
- **已落（2026-12-08，实现 `4e97148` + 收口本笔）**：
  - 契约 pin `tellurion-contracts` → **`v0.31.0`**（`lifecycle` 形状 + `Trigger` / `ParseTrigger`；无 `replace` / 无 `go.work`）。
  - 证据词表同批加宽（D-7）：`internal/queue/ddl.go` 的 `run_evidence_kind_vocab` 追加 `revalidation_trigger`（十五值 = 最终形态），沿用两步守卫（读定义 → 缺值才 `DROP` → 守卫 `ADD`）；不动历史 `CREATE TABLE` 文本。`internal/queue/ddl_test.go` 冻结词表断言与 `internal/pgstore/dualrun_test.go` 的「M3c 不得提前进词表」反证腿同批反转。**不新增第二张证据表**。
  - 证据 kind：`EvidenceKindRevalidationTrigger`（`internal/queue/evidence.go`）——主体必须 `subject_kind=definition` + `subject_id=definition_hash`、**不得带 `run_id`**，`SubjectKindRun` 分支显式拒该 kind。载荷校验 `internal/queue/evidence_revalidation.go`：走 `lifecycle.ParseTrigger`（严格解码 / 拒绝未知字段含 `to` / 复算指纹）+ `definition_hash == subject_id`。
  - 新包 `internal/revalidation`（分层照 `internal/monitor`）：
    - `service.go`：`Evaluate(ctx, Target)` —— 校验 target（`definition_hash` 64 小写 hex / `observed_at` UTC 秒 Z / `dormant_after_days ≥ 0`）→ 按主体读既有行 → 固定 `observed_at` 八类齐 ⇒ 幂等读回 → 调 core → **fail-closed 复核**（身份 / 时刻 / 恰好 8 条 / 冻结顺序 / 三态与坐标自洽）→ 逐条映射 `lifecycle.Trigger` 按 `(definition_hash, kind, source_ref, observed_at)` 查重后入账；`List(ctx, definition_hash)` 按写入顺序回读。
    - `source_http.go`：`HTTPSourceReader` 打 `POST {CORE_PAPER_URL}/api/paper/revalidation-sources`（60s 超时；5xx / 传输 ⇒ `ErrSourceUnavailable`、4xx ⇒ `ErrSourceRejected`、严格解码失败 ⇒ `ErrSourceMismatch`）。
    - `memory.go`：`MemoryEvidence`（走 `queue.PrepareEvidence` 同口径校验）。
  - HTTP（`internal/httpapi/revalidation.go`）：`POST /api/revalidation/triggers`（201 新建 / 200 全幂等读回）与 `GET /api/revalidation/triggers?definition_hash=`（200；无行 = 空数组，**不是** 404）；`policy.go` 角色（POST 仅 `service`；GET `viewer`/`trader`/`admin`/`service`），路由普查 `g2_test.go` 同步（54 → 56 条）。
  - 装配（`cmd/orchestrationservice`）：复用 `CORE_PAPER_URL`（与 FP / 监控同一个 core paper 服务）；未配置 ⇒ `SourceReader` 为 nil、POST 503 `revalidation_source_unwired`、GET 照常。**不加后台调度**。
  - 用例：`internal/revalidation/revalidation_test.go`（八类冻结顺序 / `unavailable` 保留 reason / fired·not_fired 透传 / 幂等不调 core / 不迁移状态 / 坏响应零写入 / 坏 target / 未装配 / 读面）、`internal/revalidation/source_http_test.go`（状态码分类 + 严格解码）、`internal/queue/evidence_revalidation_test.go`（主体规则 + 带 `to` 拒）、`internal/httpapi/revalidation_test.go`（401 / 403 / 400 / 503 / 201→200 / GET 空数组）、`internal/pgstore/revalidation_test.go`（真库：存量库词表升级 / 八行入账 / 重复只读回 / 按主体可读）。
  - 破坏验证 3 条（独立 worktree `.wt-m3c`，改坏 → 红 → 逐字节还原 + SHA256 一致 → 复绿）：M1 `not_fired` 当 `fired` ⇒ `TestRevalidationFiredAndNotFiredPassthrough` 红；M2 三值外 state（`suspended`）被洗成 `not_fired` ⇒ `TestRevalidationRejectsMalformedSources/lifecycle_state_as_trigger_state` 红；M3 `unavailable` 折 `not_fired` ⇒ `TestRevalidationUnavailableKeepsReason` 红。
- **⚠️ 已知边界（如实登记）**：
  1. **无后台调度**：本单只做显式 `POST`；按日 / 按窗口的自动再验证评估未接（重开条件 = 与监控调度同一套 `Scheduler` 模式落地）。
  2. **并发首写**（2026-12-16 已由 `ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX` 消除：库侧部分唯一索引 + 撞键回读既有行）：~~两个 `Evaluate` 同时都没看到既有行时理论上可各写一行（幂等键只在应用层查重）。治它要另立「证据唯一索引」（本单不改表、不加约束）。~~
  3. **4 类结构性 unavailable 透传**：`snapshot_changed` / `label_changed` / `definition_changed` / `execution_semantics_changed` 等依赖上游 owner 的源，本仓读不到就有读不到的原因，一律照实入账为 `unavailable` + reason，**不**在本仓补观测值。
- **② 上下文**：可观测源由 core 提供（`CORE-V3-M3C-REVALIDATION-SOURCES`）；触发形状来自 `CT-V3-M3-LIFECYCLE-SHAPES`；退役迁移归 strategy（D-6），本仓不写 `strategy.lifecycle_transitions`。
- **③ 要求**：① 八类闭集（snapshot_changed / label_changed / definition_changed / execution_semantics_changed / drift_detected / cost_capacity_invalid / dependency_upgraded / dormant_restart），每类绑定可观测源与判据（源与判据归 core）；② 同 `(definition_hash, kind, source_ref, observed_at)` 幂等；③ 读不到源 ⇒ `state=unavailable` + reason，不得当 `not_fired`；④ 触发永不携带 `to`、永不调用迁移写入面。
- **④ 约束与非目标**：不自动休眠 / 降权 / 退役；不定义判据阈值之外的业务策略；不建第二本账。
- **⑤ 验收**：`go build ./...` / `go vet ./...` / `gofmt -l .` 空 / `go test ./... -count=1 -p 1` 全绿（带 `ORCHESTRATION_TEST_DSN=…tellurion_orch_m3c_test` 实跑亦全绿，迁移连跑两遍幂等）；八类各有正例 + 反例；`TestRevalidationTriggerDoesNotChangeState`；破坏验证 3 条（未触发当触发 / 触发直接 suspended / 读不到当未触发），独立 worktree 真做。
- **⑥ 边界**：评估器在本仓；源归 core；状态迁移归 strategy；报告归 analytics（T14 只读 `run.run_evidence(kind=revalidation_trigger)`）。

#### 2026-12-08 V3.0 M4 编排一单（已授权施工）

> 来源：`tellurion-docs:docs/design/v3-0-m4-implementation-design.md` §2.1 / §5.4 / §7 / §8.2 / §10 的 T3 行、D-3、D-7、§4.0 第 3 条（kind 名 `model_evaluation`）；用户 2026-12-08 授权 M4。

<a id="ORCH-V3-M4-MODEL-EVAL"></a>

##### `ORCH-V3-M4-MODEL-EVAL` ｜ 预注册对照 + 评估调度 + 证据 kind `model_evaluation` [P1] ✅ 2026-12-08

- **① 目标**：模型评估的预注册闸、试验计数与结论证据全部落在**既有**主账上（`run.research_protocols` / `run.research_trials` / `run.run_evidence`），不新建第二本账、不重算任何指标。
- **已落（2026-12-08，单提交）**：
  - 契约 pin `tellurion-contracts` → **`v0.32.0`**（`model` 包 `ModelEvaluation` + `Validate` / `ComputeContentHash` / `ParseModelEvaluation`；无 `replace` / 无 `go.work`）。
  - 证据 kind 同批加宽（D-7）：`EvidenceKindModelEvaluation = "model_evaluation"`（`internal/queue/evidence.go`）+ `run_evidence_kind_vocab` 十六值（`internal/queue/ddl.go`，共用两步守卫：`pg_get_constraintdef` 读定义 → 缺值才 `DROP CONSTRAINT IF EXISTS` → 守卫 `ADD`），历史 `CREATE TABLE` 文本一字未动；`internal/queue/ddl_test.go` 冻结词表断言与「缺值即红」反证腿同批加宽。**不建第二张证据表**、**不扩** `contracts/evidence/bundle.go` 的 7 类。
  - 主体口径：`kind=model_evaluation` 必须 `subject_kind=definition` + `subject_id=definition_hash`（64 位小写 hex）、**`run_id` 为空**；`SubjectKindRun` 分支与 `run_id` 旧写法显式拒该 kind。
  - 载荷校验 `internal/queue/evidence_model_evaluation.go`：走 `model.ParseModelEvaluation`（严格解码 / 未知字段拒 / 复算指纹）+ 主体形状判据。`passed` 缺扣费后增量、`unavailable` 带数值、未知裁决值在**契约门**被拒，本仓不复刻阈值。
  - 新包 `internal/modeleval`：`Service.Evaluate(ctx, Request)` = 协议坐标 → 冻结协议读回（`ErrProtocolNotPreregistered`）→ 基线坐标（`ErrBaselineRefRequired`）→ 定义身份（复用 `research.ValidateDefinitionHash`）→ 组装 + 契约 `Validate`（`ErrInvalidEvaluation`）→ 预算（`CountAttempts+1 > max_trials` ⇒ `ErrTrialBudgetExhausted`）→ 落证据（`evidence_id = eval_id`，主体 definition）→ 追加 trial 行（`attempt = 既有 + 1`；`passed/failed/inconclusive/unavailable` → `passed/failed/inconclusive/environment_failed`）。**证据先写、计数随后**：证据失败不占预算，计数失败不补写第二条 attempt。
  - 不重算指标（ADR-048）：OOS 指标与扣费后增量是**调用方注入**的 core / analytics 产物；协议里的 `baseline_ref`（版本化口径引用）与评估载荷里的 `baseline_ref`（可寻址坐标）是两件事，不互相顶替。
  - 用例：`internal/queue/evidence_model_evaluation_test.go`（合法入账 / 无协议或无基线载荷 / 未知裁决 / `passed` 缺增量 / `unavailable` 带数值 / 未知字段 / 主体规则（run 主体与 `run_id` 写法）/ 未知 kind 仍拒 / 旧 kind 行为不变）、`internal/modeleval/service_test.go`（无协议零写入 / 无基线 / 计数 1→2 且预算耗尽即拒 / 证据 kind + 主体 + 载荷严格回读 / 裁决耦合拒 / 定义身份拒）、`internal/pgstore/modeleval_test.go`（真库：词表含 `model_evaluation` / 两行证据 / trial 计数 2 / 预算耗尽后计数与证据均不增）。
  - 破坏验证 3 条（独立 worktree，改坏 → 红 → 逐字节还原 + SHA256 一致 → 复绿）：① 无协议放行 ⇒ `TestEvaluationRequiresPreregisteredProtocol` 红；② 试验计数归零（`CountAttempts` 恒 0 / attempt 恒 1）⇒ `TestTrialCountingOnlyIncreases` 红；③ 建第二张证据表（新增 `run.model_evaluations` DDL）⇒ `TestMigrationsCoverAllRunTables` 红。
- **⚠️ 已知边界（如实登记）**：
  1. **无后台调度**：本单只有显式入口 `Evaluate`（设计 T3 的「评估调度」= 这条编排入口）。按协议批量自动评估要等 analytics 的扣费后增量报告端点（T5）与 core 基线/实际指标读面（T4）发布后另立单；在此之前编一个取不到数的客户端只会造出无法验证的路径。
  2. **并发首写**：两次 `Evaluate` 同时读到同一 `attempts` 会各写一条 attempt 相同的 trial 行（PK 含 `trial_id`，不冲突）⇒ 预算可被并发挤过一格。治它要另立「协议级计数唯一索引」单（本单不改表）。
  3. **无幂等键**：证据是审计流水，重复提交同一条结论会各写一行（换 `eval_id`）；重放同一 `eval_id` 被证据主键拒，错误可见、不静默。
- **② 上下文**：协议 / 计数 / 证据三处既有落点见 `internal/research/store.go` 与 `internal/queue/ddl.go` 的 `run.run_evidence`；`model` 形状来自 `CT-V3-M4-MODEL-SHAPES`（contracts `v0.32.0`）；制品与校准归 strategy（T2）、确定性基线归 core（T4）、扣费后增量报告归 analytics（T5）。
- **③ 要求**：① 预注册复用 `run.research_protocols`（不新建第二本账）；② 计数复用 `run.research_trials` 且只增不减；③ 结论落既有 `run.run_evidence` 新 kind `model_evaluation`，同批扩库侧词表；④ 无协议 / 无基线 ⇒ 拒。
- **④ 约束与非目标**：不重算指标；不建第二本证据账 / 计数账；不改 `contracts/evidence/bundle.go` 的 7 类；不写 `lifecycle` 状态、不碰 promotion / FP / 双跑账本；不接 core / analytics 出网。
- **⑤ 验收**：`go build ./...` / `go vet ./...` / `gofmt -l .` 空 / 受影响包 `go test ./internal/queue ./internal/modeleval ./internal/pgstore -count=1`（带 `ORCHESTRATION_TEST_DSN` 时真库腿实跑）；破坏验证 3 条独立 worktree 真做真还原。
- **⑥ 边界**：预注册 / 计数 / 证据在本仓；制品与校准归 strategy；基线与实际指标归 core；扣费后增量报告归 analytics。


#### 2026-12-06 V3.0 M0 研究协议主账（`ORCH-V3-M0-RESEARCH-LEDGER`）✅ 2026-12-15

> 来源：`tellurion-docs:docs/design/v3-0-m0-implementation-design.md`（`f435309`，orchestration 行）。契约形状 `tellurion-contracts/research v0.25.1`。

- **已落（2026-12-06，单提交）**：`run.research_specs` / `research_protocols` / `research_trials`（十二张表，只插不改）+ `internal/research`（形状别名到契约、canonical/hash 调契约、预算按 attempt、三态映射 environ 优先）+ `pgstore.Research` + 七条 `/api/research/*`（登记 / 读回 / replay / trials / trial 结论）+ `internal/researche2e` 骨架。判据：`go test ./internal/research`、`go test ./internal/httpapi -run TestResearch`、`ORCHESTRATION_TEST_DSN=… go test ./internal/pgstore -run TestPGResearch`、`go test ./internal/researche2e`；破坏验证四条（hash 校验、预算闸、legacy 晋级、账本故障映射）各自红后还原。
- **已落（2026-12-07，`ORCH-V3-M0-C1-OWNER-INTEGRATION`，单提交）**：上条「剩余 ①」的真实 owner 联调——
  - `cmd/orchestrationservice` 装配 `researchStore` / owner resolver / 日历 / 票池解析门（`DATA_URL` / `DATA_SERVICE_TOKEN` / `ANALYTICS_URL` / `ANALYTICS_SERVICE_TOKEN`），此前生产二进制 `/api/research/*` 全 404 的装配缺口已补；
  - 协议登记对拍真实 owner 读回端点（data `universe_id` / analytics `label_id` wire，hash 不符 `409 ref_hash_mismatch`，身份漂移 / 读不到 `404 ref_not_found`）；
  - replay 前按冻结 `base_run_spec.start_date` 调 data 的研究解析端点取票池：研究旗标闸（`pit_eligible=false` ∧ `not_asserted` ∧ `retrospective_replay` ∧ `research_only`）与完整性闸（`status=ok` ∧ `unavailable_count=0` ∧ 成员非空），成员注入下发 base 的 `stock_pool`；**不走** `ResolveUniverse` 显式符号路径；
  - 判据：`go test ./internal/research`、`go test ./internal/httpapi -run TestResearch`、`go test ./internal/researche2e -run TestC1`、`go test ./cmd/orchestrationservice -run 'TestAPIOptions_Research|TestResearchAssemblyGates'`；验收腿 `TestC1UniverseMembershipMatchesFixture`（协议登记 → 引用解析 → 成员列表与 data 夹具 `universe_50.json` 一致，三个 `as_of` 窗口），失败腿 `TestC1UniverseFailurePaths`（ref 缺失 / hash 漂移 / 缺上市数据 / `as_of` 越界）。
- **已落（2026-12-07，`ORCH-V3-M0-C3-REAL-REPLAY`，单提交）**：上条「剩余 ②」的真实 core WFA 端到端 replay——
  - OOS 证据**生产端点** `POST /api/research/trials/{trial_id}/oos-evidence`（**无入参**，调用方传字段即 400）：折边界取父记录上 core 签发的窗锁、逐窗四指标取 core 报告、`overall_pass` 取 core metrics 响应、`candidate_version_hash` 取 `run.run_artifacts.version_hash`；写既有 `run.run_evidence(kind=oos)`，**不建第二证据账**；
  - `internal/researche2e` 增真栈腿 `TestRealReplayAgainstStack`（env-gated，缺 `C3_REAL_ORCHESTRATION_URL` 即 skip；坐标缺失 `t.Fatalf`）：登记 → replay → 父作业收敛 → OOS 证据 → 三态结论 → 重试计数，全程打真 orchestration / core / PG；原骨架（httptest + 桩）保留；
  - 真栈实跑证据（隔离栈 `tellurion-c3`，183xx 段）：trial `1549b9b5cb4027e24ed612371d43d745`、parent `6333e5fba38c2bbb04e75cf58918b140`（3 折 / purge 2 + embargo 2，窗锁 `oos_status=locked` `oos_valid=true`，digest `49c7eaf1…`）、耗时 5m51s、OOS 行 `evidence_id=d233a5a1…`（`payload_hash=63180ac1…`）、core 指标 `avg_test_sharpe=-1.7000084786585117` `pass_rate=0` `overall_pass=false` ⇒ 结论 `failed / overall_pass_false`（**合法 failed，平台侧通过，ADR-052**；未改参数、未放宽判据、未换窗口）；
  - 四条破坏验证（独立 worktree，改坏 → 红 → 逐字节还原 + SHA256 一致 → 复绿）：hash 校验短路（M1）、预算按 trial_id 去重（M2）、`legacy/unfrozen` 放行（M3）、成交数读不到仍判 passed（M4）。
  - **三态真实触发取证（真栈故障注入，不是代码分支）**：`failed` = 本次真跑（C3 attempt 1 + 3 条 a-priori 探针全部 `overall_pass=false`）；`inconclusive` = 探针取证前读结论 ⇒ `inconclusive / oos_evidence_absent`；`environment_failed` = 两条真实故障——停 core ⇒ `walkforward_result_unreachable`、把 `run.run_evidence` 改名（账本读不到、trial 行仍读得到）⇒ `evidence_ledger_unreachable`，两者都 HTTP 200 且**优先于**已成立的 `failed`，故障解除后结论回到 `failed / overall_pass_false`。**`passed` 未取得真实触发**：C3 + 3 条探针共 4 次真跑全 `overall_pass=false`，**不再继续搜策略**（继续搜等于把「通过」变成 p-hacking 的产物）；`passed` 分支由 core `overall_pass` 数据驱动、与 `failed` 同一条代码路径，另有 `TestConclusionMapping` 覆盖。
  - **重试取证**：换幂等键 + 同 `trial_id` ⇒ `attempt=2`、`created:false`、**同一** `parent_job_id`（父作业身份 = `plan_hash` 内容寻址 ⇒ 不重新执行）；读面 `attempts=2` 且 attempt 1 的 `parent_job_id` / `status` / `created_at` 逐字未改；`GET /api/research/protocols/{id}/{ver}/trials` 的 `trial_count=1` / `attempt_rows=2`；`docker restart` 编排进程后 attempts 与时间戳逐字节不变（**跨重启不归零**）。
  - **如实边界（读面）**：整库不可达（停 PG）时 `GET /api/research/trials/{id}` 先崩在 trial 行读取 ⇒ HTTP 500 `internal` + `/readyz` 503，**不是** `environment_failed`——「账本故障优先」只在 trial 行读得到、账本读不到时成立（流向见 `dataflow.md` §9.1）。
- **已落（2026-12-07，`ORCH-V3-M0-EXIT4-LEGACY-UNFROZEN-MARK`，单提交）**：M0 出口 #4 的**补实现**（主任裁决：补实现，不改验收口径）——旧读面新增 `registration` 标记（additive，旧字段与状态码一个不动）：
  - 判据只有一条：研究账本 `run.research_trials` 里有没有命中该坐标（`run_id` 或 `parent_job_id`）的 trial 行；命中 ⇒ research 对象（`registration_mode` / `evidence_eligibility` 取**冻结协议原值**、`legacy=false`），未命中 ⇒ `registration_mode=legacy_unfrozen` + `legacy`/`unfrozen` 为真（`evidence_eligibility` 省略，不发明契约词表外的值）；
  - 覆盖七处读面：`GET /api/runs/jobs`、`GET /api/runs/jobs/{id}`、`/{id}/provenance`（契约 `ProvenanceView` 原样内嵌 + 新键）、`/{id}/evidence`、`/{id}/evidence-attempts`、`/{id}/evidence-pack`（200 与 503 都带）、`GET /api/runs/parents/{id}`；列表读面逐行带（一次批量查账本）；
  - `promotion_eligible` 由 `research.CheckPromotionEligibility` **现算** —— 这条判据此前只有单测、没有生产调用方，读面接上后与 409 `legacy_unfrozen` 同源；
  - 判定**不返回 error**：store 未实现坐标查询 / research service 未装配 / 账本读失败 / 协议读不回，一律保守落 `legacy` + 可区分的 `reason`（`research_ledger_unconfigured` / `research_ledger_unreachable` / `research_protocol_unreachable`），**旧读面仍 200**；如实边界：账本不可达期间 research 对象会被误标成 legacy（保守方向，不反向洗白）；
  - 判据：`go test ./internal/research -run TestRegistration`、`go test ./internal/httpapi -run TestRegistration`、`ORCHESTRATION_TEST_DSN=… go test ./internal/pgstore -run TestPGResearchTrialsByCoordinates`（真库腿）；字段 / reason 词表 / 三条硬纪律见 `api-schema.md` §10，流向与失败表见 `dataflow.md` §10。
- **收口（2026-12-15，跨仓核对后；前一版分拣把 ③ 记为「剩余」与 agent 台账不符，此处更正）**：原「剩余 ③」**已由 `tellurion-agent` 完成**，本单无剩余可落地项。
  - 条目原文与状态：agent `docs/TASKS.md` 的 `AGENT-V3-M0-PROTOCOL-CONSUME`（L69）与 `AGENT-V3-M0-RESEARCH-CONTEXT-CONSUME`（L82）均 **✅ 2026-12-07**；后者来源行逐字写着「orchestration `docs/TASKS.md` 的 M0 剩余 ③」。
  - commit（agent 仓，2026-12-07 前后尚无 PR 流程，直接落 main，证据在 `tellurion-agent:reports/v2/M0-01/mutation.log`）：`fce5b91`（protocol_ref 冻结重放 + `research_context` + legacy 标记）、`ec9aeab`（切 contracts v0.25.1，消费侧改用契约类型）、`a203944`（C2 真栈 8 场景联调）、`603c10e`（ResearchContext 读回消费 + agent→core 回测腿真跑通）；合入 `ca93dbc`。
  - 代码落点（已逐条核对）：`pkg/ai/pipeline/pipeline.go` 把 `ExperimentContext.ResearchContext` 写进 `params["research_context"]`（序列化/写回失败即判该次尝试失败并记 `params.degraded.research_context=failed`）；`pkg/ai/research/consume.go` 的 `Consume` 用契约 `ParseResearchContext` 严格解码 + `Validate` 判 `present` / `legacy_unfrozen` / `invalid` 三态；读面 `GET /api/explore/runs/{runID}/research-contexts`（未装配 / 读库失败 503 `research_context_unavailable`）。
  - 真实测试（本机克隆 agent 仓实跑全绿）：`go test ./pkg/ai/pipeline -run 'TestExecute_WritesResearchContextInParams|TestExecute_ResearchContext' -count=1 -v`（3 条 PASS，含「params 键集合精确」与「写回失败可见」）、`go test ./pkg/ai/research -run TestConsume -count=1`、`go test ./cmd/ai -run 'TestResearchContexts|TestExploreProtocol' -count=1`。
  - **本仓读面不需要改**：agent 的 `ResearchClient.GetProtocol` 直接消费本仓 `GET /api/research/protocols/{id}/{version}` 的 `{protocol_id, version, content_hash, canonical, registration_mode, evidence_eligibility, frozen_at}` 七个字段（canonical 原样取回、交契约 `ParseResearchProtocol` 复算 hash），与 `researchProtocolView` 逐字段对得上。
  - 交叉复核 agent C2 记录的 purge>0 切窗分歧：当前本仓**不复现**——`internal/plan/walkforward.go` 已是「purge 裁训练段尾 + embargo 在测试段前」的两段口径，`TestWindowParityWithCore` 用 `testdata/window_parity.json` 钉住，且 2026-12-07 C3 真跑（purge 2 + embargo 2）通过窗锁校验。
- **原「唯一未收口边界（不属本单）」已解除**：「报告类证据」剩余项 B3（core `champion_stage_source` 消费 + core walkforward 产 OOS 证据）已于 2026-12-15 由 core `CORE-V2-V43-P5-REPORT-EVIDENCE` 收口（PR #18 / merge `1a5535b`）⇒ `ORCH-V2-V43-P5-REPORT-EVIDENCE` 全条 ✅；本仓 B1 三条写入口的落库面缺口已于 2026-12-15 补齐（`internal/httpapi/policy.go` 的 `service` 角色 + 路由普查 + `api-schema.md` §6 的 59 条）。
- **2026-12-15 判据实跑（无 `ORCHESTRATION_TEST_DSN`）**：`go build ./...` / `go vet ./...` / `gofmt -l .` 空 / `go test ./internal/research ./internal/httpapi ./internal/queue ./internal/pgstore -count=1` 全绿；`internal/pgstore` 真库腿 62 条按设计 SKIP（**未验证真库**，本机无 PG）。
- **已知缺口（2026-12-07 实测，归属 core / C4）**：协议冻结的 `commission_rate` / `slippage_rate` / `seed` 在下发时被 core worker 的 `specEnvelope`（`tellurion:internal/orchestrationworker/spec.go`）**静默丢弃**——该信封没有这三个字段，`json.Unmarshal` 忽略未知键。引擎实际成本来自部署配置（`config/analysis-service.yaml` 的 `backtest.commission_rate=0.0003` + contracts `fees.DefaultSlippageRate=0.001`）。C3 本次真跑数值恰好等于冻结值，但**靠部署配置巧合，协议并未强制**。重开条件：core 侧接住这三个字段（或编排下发 `kind=shadow_spec` 证据复核实际生效值）。本仓**不代做**、不 mock。 — **2026-12-09 已补齐（core `I-V40.P3` 执行期核对）**：core worker 的 `specEnvelope` 现解析 `commission_rate/slippage_rate/seed`（`CaliberFromSpec`），执行前用引擎实际读口 `EffectiveCostCaliber/EffectiveSeed` 比对——成本声明了且不等 ⇒ **拒跑**（`locked_params_drift`，写 failed 行、不落正常产物）；成本相等 ⇒ 结果面写 `locked_params_verification=verified`；`seed` 声明但引擎不同（引擎无随机路径，seed 只进 provenance/hash）⇒ 如实 `unverifiable`（不冒充 verified）。协议成本不再靠部署配置巧合。判据：`go test ./internal/orchestrationworker -run TestExecute_ -v`（3 条本缺口用例，含独立 worktree 破坏验证：关掉核对则 drift 用例红）。
- **明确不做**：M1 `StrategyDefinition` / `PortfolioPolicy`、M2 双重复核 / 自动晋级、组件化事件触发。

#### 2026-11-30 v2.0 门禁任务单（已收口）

> 来源：`tellurion-docs:docs/design/v2-0-target-architecture.md` §4/§6。本仓目标增量 = 按门禁调度重放、样本外、影子与前瞻 paper 对照，保留任务与证据坐标。
>
> `ORCH-V2-P1A-REPLAY-JOB` 与 `ORCH-V2-P1C-CORRELATION-EVIDENCE` 均 ✅（2026-11-30）：原文与施工记录在归档「2026-11-30 收口」节，索引见归档顶部检索表。
>
> **自动影子 / 前瞻 paper 对照仍不立项**：属 P2b，未触发（需 P2a 通过 + 动态选包 ADR Accepted）。2026-12-01 起**机制**（显式提交的影子任务）另立 `ORCH-V2-P2B-SHADOW-JOB`，**开关仍关**——不因机制存在就自动产生影子任务。

> ✅ 2026-12-15 `ORCH-V2-V43-P5-REPORT-EVIDENCE` · B3 由 core `CORE-V2-V43-P5-REPORT-EVIDENCE` 收口（PR #18 / merge `1a5535b`）；原文与施工记录在归档「2026-12-15 收口」节，索引见归档顶部检索表。

#### 2026-11-13 五角审查 · 档 4（已收口）

> `ORCH-CI-GATES` 已 ✅（2026-11-13），原文与施工记录在归档「2026-11-13 收口」节，索引见归档顶部检索表。

**挂起 / 外部依赖只剩三条**（① `I-V43.P2` 参数包执行宿主 ⏸，重开 = V2 参数包身份 + 判定口径出现；② core 同步腿的幂等落库 ⏸，台账指针 = `tellurion:docs/TASKS.md` 的 `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST`（2026-12-16 新立），重开 = core 落库且本仓 pin 的版本包含它；③ `ORCH-V32-P3-PREMARKET-JOB`（`I-V32.P3`）⏸，重开 = core 提供盘前降级应用入口；三条同见上节「自 `ORCH-V2-P2D-SKILL-EXEC` 拆出的后续另立单」与本节；`I-V40.P3` 已于 2026-12-04 收口，同节的「事件触发技能」已于 2026-12-15 按已确认口径 ❌ 关闭——不做本仓事件源，由调用方带幂等键走 `POST /api/runs/skills`）；**`ORCH-V2-V43-P5-REPORT-EVIDENCE` 的 B3 已于 2026-12-15 由 core 收口（全条 ✅，见归档「2026-12-15 收口」节），本仓无未做项**（B1 入账与 B2 证据包三态读面已于 2026-12-01 落）；此前无未做项（截至 2026-12-04：`ORCH-V2-P2D-SKILL-EXEC` 全套判据收口并移入 2026-12 归档；2026-12-01：`ORCH-V2-P1D-GRID-BUDGET`、`ORCH-V2-P2B-SHADOW-JOB` 与 `ORCH-V2-P2D-SKILL-EXEC` 第一切片同日收口并移入 2026-12 归档；此前 ORCH-V2 的 P1A / P1C、`X-CI-RACE-STATICCHECK`、ORCH-RATELIMIT、`ORCH-CI-GATES` 均已收口归档）。已收口单的正文与施工记录全部在归档文件里；新增工作一律另立单。

> 2026-12-14 登记的既有红 `ORCH-TEST-PROMOTION-REVIEW-RED`（`TestPromotionReviewEndpoint` + 连带覆盖率门）已 ✅（2026-12-15）：判定为用例期望过期，原文与收口记录在归档「2026-12-15 收口」节，索引见归档顶部检索表。


<a id="ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX"></a>

#### `ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX` ｜ 证据幂等键唯一索引 ✅ 2026-12-16

- **① 目标**：`run.run_evidence` 的两种带幂等键证据（`actual_vs_expected` / `revalidation_trigger`）由库侧部分唯一索引兜底，消除「并发首写两个请求都没看到既有行、各写一行」的窗口；其余只追加 kind 的审计流水语义不变。
- **② 上下文与真库前置（查重 SQL，实测）**：
  - 两条键（应用层写死）：`actual_vs_expected` = `(definition_hash, period_start, period_end)`；`revalidation_trigger` = `(definition_hash, kind, source_ref, observed_at)`；载荷字段均在 `payload_json`（非数字字符串，JSONB 规范化不改值）。
  - 真库查重 SQL：
    ```sql
    SELECT payload_json->>'definition_hash', payload_json->>'period_start', payload_json->>'period_end', count(*)
    FROM run.run_evidence WHERE kind = 'actual_vs_expected'
    GROUP BY 1,2,3 HAVING count(*) > 1;
    SELECT payload_json->>'definition_hash', payload_json->>'kind', payload_json->>'source_ref', payload_json->>'observed_at', count(*)
    FROM run.run_evidence WHERE kind = 'revalidation_trigger'
    GROUP BY 1,2,3,4 HAVING count(*) > 1;
    ```
  - 实测（2026-12-16，本机 PG 16 `127.0.0.1:5432`）：真库 `tellurion` 仅 `shadow_spec` 21 行，两种 kind 均 0 行 / 0 重复；本机其余带 `run.run_evidence` 的库（`tellurion_orch_m1_test` / `tellurion_orch_m3_test`（`actual_vs_expected` 1 行）/ `tellurion_orch_m3c_test` / `tellurion_orchestration_test`）查重同样 0 重复。**确认无重复后才建唯一索引**；若将来某库查出重复键，必须先清重并复跑查重 SQL 至 0 重复再前滚（迁移不做静默去重，`CREATE UNIQUE INDEX` 会直接失败）。
- **③ 落点**：
  - `internal/queue/ddl.go` 追加两条 `CREATE UNIQUE INDEX IF NOT EXISTS`（只前滚）：`run_evidence_actual_vs_expected_idem_uidx` / `run_evidence_revalidation_trigger_idem_uidx`（均为部分唯一索引，谓词限各自 kind）。
  - `internal/queue/errors.go` 新增 `ErrEvidenceIdempotencyConflict`；内存实现（`queue.EvidenceStore` / `monitor.MemoryEvidence` / `revalidation.MemoryEvidence`）同口径拒同键；`pgstore.Evidence.SaveEvidence` 按唯一违约约束名映射该哨兵（主键冲突仍是重复 `evidence_id`）。
  - `internal/monitor` / `internal/revalidation` 捕获撞键后回读既有行折成 `created:false`（并发首写双方都返回成功且同 `evidence_id`）。
  - 文档同批：`docs/db-schema.md`（§1 表行 + §4 追加记录）、`docs/ARCHITECTURE.md` §10.5 / §10.6、`docs/api-schema.md` 两条幂等段、`internal/monitor` 注释。
- **④ 验收 / 证据**：
  - 真库查重：上述 SQL 在 `tellurion` 等库实跑均 0 重复（见 ②）。
  - `go test ./internal/queue/... ./internal/monitor/... ./internal/revalidation/... -count=1` 全绿（含 `evidence_dedupe_test.go` 内存判据、服务冲突回读单测）。
  - 真库（`ORCHESTRATION_TEST_DSN=…tellurion_orchestration_test`）：`go test ./internal/pgstore -count=1 -run 'TestPGEvidence_UniqueIndex|TestPGEvidence_Concurrent|TestMigrateIsIdempotentAndCreatesTheWholeSchema|TestPGMigrationsAreReplayable' -v` 全 `PASS`（含两条并发首写用例：只落 1 行 / 8 行且双方同 ID）。
  - `-race`：`go test -race ./internal/queue/... ./internal/monitor/... ./internal/revalidation/...` + 新 PG 并发用例全绿。
  - 全仓：`ORCHESTRATION_TEST_DSN=… go test ./... -count=1` 除既有登记红 `TestPromotionReviewEndpoint`（`ORCH-TEST-PROMOTION-REVIEW-RED`）外全 `ok`。（2026-12-18 订正：此处「除既有登记红…外」为当时分支上的残留旧口径；该红 2026-12-15 已收口，2026-12-18 复核全包 `ok`。）
- **⑤ 边界**：本次只加库侧约束与撞键回读；不清理任何历史行、不做跨表去重；`model_evaluation` 等无幂等键 kind 仍只追加（不误伤）。

## 2026-12-16 台账归档搬入（盘前读回面子单）

> 来源：2026-12-16 台账归档（docs-governance）。本批只改台账，零代码；以下已收口 ✅ 条目
> （主单 `ORCH-V32-P3-PREMARKET-JOB` 的子单）自 `docs/TASKS.md` 逐字搬运，含原 `<a id>` 锚，未改写、未重算证据。

<a id="orch-v32-p3-premarket-readback"></a>
#### `ORCH-V32-P3-PREMARKET-READBACK` ｜ 盘前结论证据读回面（主单 `ORCH-V32-P3-PREMARKET-JOB` 的子单）[P1] ✅ 完成（2026-12-16）

- **施工记录（2026-12-16）**：
  - `internal/httpapi/evidence.go`：`GET /api/runs/premarket/{trading_day}`，复用 `EvidenceStore.ListEvidenceBySubject`
    （主体 `premarket_job` + `preopen:<day>`），回三态 + `triggered_at` + `reason` + 证据身份
    （`evidence_id` / `payload_hash` / `recorded_at`）；`degraded` 附 core 决策。
  - `internal/httpapi/api.go` / `policy.go`：路由仅在证据门装配时注册；进 `/api/*` 策略表（`service` 角色）。
  - 错误码：无该日证据 ⇒ 404 `premarket_not_found`；行在但载荷坏 / 坐标不符 / 结论不在三态词表 ⇒
    500 `premarket_evidence_unreadable`（不猜结论）。
  - 判据：`go test ./internal/httpapi -run TestPremarket -v`（三态 / 空结果 / 鉴权 / 幂等重放）+
    `go test ./internal/httpapi -run TestPolicyCoversAllRoutesAsService -v`（新路由进鉴权普查）。
- **① 目标**：让调用方与运维按 `trading_day` 读回盘前结论（三态 + 触发时点 + 原因），不必直连 SQL。
- **② 上下文**：证据已由主单写 `run.run_evidence`（`kind=premarket_job`，主体 `premarket_job:preopen:<day>`）；
  `EvidenceStore` 已有 `ListEvidenceBySubject`，HTTP 层已有 `evidence.go` 的读面骨架。
- **③ 要求（可判定口径）**：
  ① 只读端点 `GET /api/runs/premarket/{trading_day}`；`trading_day` 必须 `YYYY-MM-DD`（否则 400 `invalid_params`）。
  ② 返回三态 `healthy` / `degraded` / `failed`、`triggered_at`、`reason`；`degraded` 附 `degradation`
    （applied / posture / cap_multiplier / threshold_set_version / post_max_position_weight）。
  ③ 无证据行 ⇒ 404 `premarket_not_found`；载荷不可读 ⇒ 500 `premarket_evidence_unreadable`。
  ④ 鉴权：进 `/api/*` 策略表，`service` 角色；无凭证 401、角色不足 403。
  ⑤ 幂等：重放（调度器再次 tick）后仍只有一行，两次读回 `evidence_id` 一致。
- **④ 约束与非目标**：不新造存储 / 不建第二本账；不改写入侧载荷形状；不做三态聚合（一行一条结论）；
  不把「没记过」伪装成三态之一。
- **⑤ 验收**：`go test ./internal/httpapi -run TestPremarket -v` 全绿（MemoryEvidence 覆盖三态 / 空结果 / 鉴权 / 幂等）；
  `docs/api-schema.md` 已登记端点与错误码；全量 `go build ./... && go vet ./... && go test ./...` 绿。
  真栈（真 data + 真 core + 真 PG）未跑 ⇒ **🔶**，不得声称已在真环境生效。
- **⑥ 边界**：`internal/httpapi`（读面 + 路由 + 策略表 + 用例）、`docs/api-schema.md`、本台账；
  不触 `run.backtest_jobs` 等既有表结构，不新增 DDL。

## 2026-12-16 收口（盘前作业主单）

> 来源：2026-12-16 台账收口（docs-governance，只改文档）。QA 真栈验收补齐「缺数据 ⇒ `degraded`」最后一条缺口后，
> 主单 `ORCH-V32-P3-PREMARKET-JOB` 转 ✅ 并整条搬入本节：原 `<a id>` 锚保留、正文逐字搬运，仅按新事实更新真栈验收 ④、
> 「未验证」清单与六字段 ⑤，并追加收口记录。子单 `ORCH-V32-P3-PREMARKET-READBACK` 留在「2026-12-16 台账归档搬入（盘前读回面子单）」节，未动。

<a id="ORCH-V32-P3-PREMARKET-JOB"></a>
#### `ORCH-V32-P3-PREMARKET-JOB` ｜ 盘前固定时点作业（`I-V32.P3`，验收 `E-V32-2`）[P1] ✅ 完成（2026-12-16：作业与探针已接线并合并（PR #14 / merge `0ec6329`）；真栈 5/5，最后一条「缺数据 ⇒ `degraded`」由 QA 真栈补齐，见正文 ④ 与「收口记录」）

> 子单：读回面 = [`ORCH-V32-P3-PREMARKET-READBACK`](#orch-v32-p3-premarket-readback)（✅ 2026-12-16，原文已归档；
> `GET /api/runs/premarket/{trading_day}`）；真数据探针接线在同日主单施工记录内（真栈验收见正文 ④/⑤ 与「未验证」）。

> 来源：`tellurion-docs:docs/design/v2-0-implementation-design.md` §3 第 707 行 `I-V32.P3`（落点 = 本仓
> `internal/queue` 盘前固定时点作业，验收 `E-V32-2`、判据 `go test ./internal/queue -run TestPreOpenJob -v`）；
> 关联 core 台账 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE`（其 `E-V32-3`「盘前缺数据保守降仓」的执行面在 core）。

- **施工记录（2026-12-16）**：重开条件（core 提供盘前降级入口 + 改白名单为接线）已满足，本条由 ⏸ 转施工记录。
  - **core 入口（已落地）**：`POST /api/risk/overnight_degrade`（core 仓 `cmd/analysis/handlers_governance_overnight.go`），
    service-only + `run:read`，幂等键 `(job_kind=preopen, trading_day)`，判不了如实失败；core 的
    `governance_overnight_unwired_test.go` 已从「零生产调用点」翻转为接线断言（详见 core 台账 `E-V32-3` 收口节）。
  - **本仓实现**：
    - `internal/queue/preopen.go`：`PreOpenScheduler`（交易日历 → 开盘前 `N` 分钟 → 幂等 → 调 core 入口 → 写证据；
      `Run(ctx, tick)` 周期触发），`StaticPreOpenProbe` 保留为测试 / 停机维护窗口的静态探针，
      失败告警复用 `SkillAlarm` 通道（`SkillFailurePreopenCalendar` / `SkillFailurePreopenDegrade` / `SkillFailurePreopenEvidence`）。
    - `internal/queue/preopen_probe.go`（2026-12-16 真探针接线）：`HTTPPreOpenProbe` 读 data 的
      `GET /api/v1/trading/calendar` 与 `POST /api/v1/ohlcv/bulk`，按返回逐票判定
      `trading_calendar:<day>` / `ohlcv:<symbol>:error|no_data|stale|no_result`；非 2xx / 超时 / 形状不符
      折 `ErrPreOpenProbeUnavailable`（调度器转成 `preopen_probe: …` 缺失项并保守降级，绝不静默判齐备）。
    - `internal/queue/preopen_http.go`：`HTTPPreOpenClient` 调 core `POST /api/risk/overnight_degrade`；
      5xx / 连接失败折 `ErrPreOpenDegradeUnavailable`，4xx 折 `ErrPreOpenDegradeRejected`。
    - `internal/queue/evidence_premarket.go`：`kind=premarket_job` 的载荷形状 + 主体自洽（`subject_id=preopen:<trading_day>`）；
      `internal/queue/ddl.go` 的词表（`kind` 与 `subject_kind` 均加 `premarket_job`）+ `internal/queue/ddl_test.go` 白名单。
    - `cmd/orchestrationservice/main.go`：装配（`-preopen-enabled` **默认关闭**；启用需 `CORE_BACKTEST_URL` +
      `DATA_URL` + `-preopen-probe-symbols`，任一缺失即拒绝启动；`-preopen-probe-lookback-days` 默认 10）。
    - `internal/httpapi/evidence.go`（子单 `ORCH-V32-P3-PREMARKET-READBACK`）：`GET /api/runs/premarket/{trading_day}`
      读回三态 + 触发时点 + 原因，复用 `EvidenceStore.ListEvidenceBySubject`，不新造存储。
  - **合并（2026-12-16）**：作业骨架（`preopen.go` / `preopen_http.go` / `evidence_premarket.go`）落 `90080bb`；
    真数据探针与读回面接线 = PR #14 / merge `0ec6329`（`feat(preopen): premarket evidence readback + real data probe (#14)`）；
    两者均已在 `origin/main`。
  - **✅ 已接线（真跑绿）**：交易日判定（不早于今天的第一个交易日）；开盘前提前量（时区/开盘时刻/提前量走配置）；
    幂等（键 `(preopen, trading_day)`，证据在 `run.run_evidence`，跨重启靠证据存在性去重，不重调 core、不写第二行）；
    缺数据 ⇒ 调 core 入口并记 `degraded`；core 入口不可用 ⇒ 告警 + 记 `failed`（不静默放行）；未到盘前时点不动作；
    真实数据探针（data 日历 + 批量日线，覆盖可用 / 不可用 / 超时 / 部分缺）；结论读回面（`GET /api/runs/premarket/{trading_day}`）。
  - **真栈验收（2026-12-16 QA 环境，一次性；证据 `~/qa-evidence/2026-12-16/06-premarket-job-acceptance.log` +
    `06a-premarket-data-refresh.log`，QA 宿主）**：
    - 环境：真 core `:8085`（`10.43.163.212:8085`）+ 真 data `:8081`（`10.43.75.0:8081`）+ 真 QA PG（`postgres-0`）+
      真交易日历：QA 原日历停在 `2026-11-13` ⇒ 先经真 `data-service` 的 `trading_calendar` sync job（Tushare `trade_cal`，
      2026 全年）刷新，并用 `ohlcv_daily` sync job 把 `600000.SH` 日线补到 `2026-12-15`（真数据，非手工造行）。
      隔离 orchestration 进程（本仓 HEAD `01becc7` 构建）`-preopen-enabled -preopen-open-time 09:30 -preopen-zone Asia/Shanghai
      -preopen-tick 2s -preopen-probe-symbols 600000.SH`；场景用 `qa-ops` 临时库 `env_premarket_a/b_1216`（验完 `destroy_env`），
      最终真实环境证据行写共享 QA `tellurion` 库。
    - **① 交易日判定 ✅**：真日历 `2026-12-16` 为交易日 ⇒ 证据主体 `premarket_job:preopen:2026-12-16`（上一交易日 `2026-12-15`）。
    - **② 提前量 ✅**：`-preopen-before-open=30m`（触发点 09:00 CST，运行时刻 06:16 CST 未到）⇒ 不动作、无证据行、
      读回 `404 premarket_not_found`；`-preopen-before-open=6h`（触发点 03:30 CST 已过）⇒ 触发并落 `healthy` 行
      （`reason=data complete`、`evidence_id=22520e06a251a30d611591e9ba9bf824`）。
    - **③ 幂等重放 ✅**：同库重启进程再 tick ⇒ 仍 1 行、`evidence_id` 不变、读回 200 同一行，无第二行、不重调 core。
    - **④ 缺数据 ⇒ `degraded` ✅（2026-12-16 QA 真栈补齐）**：隔离 orchestration（本仓 `a58807f` 构建）以
      `-preopen-enabled -preopen-open-time 09:30 -preopen-zone Asia/Shanghai -preopen-before-open 6h -preopen-tick 2s
      -preopen-probe-symbols 999999.SH` 启动，`CORE_BACKTEST_URL` 指向隔离 core `800e48c`、`DATA_URL` 指向 QA data-service；
      探针标的 `999999.SH` 在 data 侧无数据 ⇒ 作业按缺数据保守降级、调 core `POST /api/risk/overnight_degrade`，
      作业结束日志 `preopen: 2026-12-16 conclusion=degraded recorded`。`run.run_evidence` 落 1 行：`kind=premarket_job`、
      `subject_id=preopen:2026-12-16`、payload `conclusion=degraded` / `posture=halt` / `cap_multiplier=0` /
      `threshold_set_version=ts-2026-12-policy-v1` / `post_max_position_weight=0`；`GET /api/runs/premarket/2026-12-16`
      200，`evidence_id` 与库内行一致、`degradation` 字段与决策一致；同库同参数同 `trading_day` 重启 orchestration 重跑，
      `run.run_evidence` 仍为 1 行。**此前阻塞（已解除）**：真 core 默认 `governance.overnight_degrade.enabled=false`
      ⇒ `503 overnight_degrade_disabled`；另起隔离 core 置开关 + 指向隔离 risk ⇒ `409 overnight_not_configured`
      （快照无 `overnight_budget` 家族）；本轮隔离 core `800e48c` 返回应用后的决策，该卡点消失。
    - **⑤ 降级不可用 ⇒ `failed` ✅**：探针符号 `000001.SZ`（窗口内无 bar ⇒ `ohlcv:000001.SZ:no_data`）⇒ 调真 core 503 ⇒
      告警 `preopen_degrade_unavailable` + 证据行 `conclusion=failed`（`reason` 含 503 / `overnight_degrade_disabled`，
      `evidence_id=b3edcef2a1aecceb4528dacc426359dd`），读回 200 同一行。
    - **真实环境一轮证据行 ✅**：共享 QA `tellurion` 库 `run.run_evidence` 落 `kind=premarket_job`、`conclusion=healthy`
      1 行（`subject_id=premarket_job:preopen:2026-12-16`、`evidence_id=5339ad185b0d7561de83f95c6c87f15e`）；部署版 orchestration
      `GET http://10.43.121.209:8088/api/runs/premarket/2026-12-16`（service 真 JWT）⇒ 200 同一行（`payload_hash` 一致）。
  - **✅ 无遗留未验证项（2026-12-16 收口核对）**：① 探针真实环境已跑（见上）；探针不识别停牌（最新 bar 不到上一交易日
    ⇒ stale ⇒ 保守降级），属已登记的行为口径、不是未验证；② 缺数据 `degraded` 结论已由 QA 真栈补齐（见上 ④）；
    ③ 读回面已由子单落地（`GET /api/runs/premarket/{trading_day}`，真栈读回已验）；
    ④ `-preopen-missing-inputs` 静态占位已删除（防止静态配置冒充「已探明」），静态探针仅保留给测试 / 维护窗口。
  - **判据**：`go test ./internal/queue -run TestPreOpenJob -v`（交易日判定 / 幂等重放 / 缺日历即失败 /
    降级入口不可用时告警 + 结论 `failed`）；无 DB 的 PG 腿按仓内约定 SKIP 并点名 `ORCHESTRATION_TEST_DSN`。
- **① 目标**：按交易日历在**开盘前固定时点**触发一次盘前作业，产出当日盘前结论并留痕；失败或缺数据时**告警并保守降级**，不静默跳过、不把「没跑」当成「正常」。
- **② 上下文**：本仓 `internal/queue` 已有队列 / worker / 固定间隔调度与键去重（`SkillScheduler` 同款骨架）；core `pkg/risk/overnight.go` 的 `ApplyOvernightDegrade` 由 `ConservativeCapMultiplier`（halt→0）钉住口径，扣在 `E-V32-3` 收口后已有生产调用点。
- **③ 要求（施工时的可判定口径）**：
  ① **哪个作业**：`job_kind=preopen`，固定时点 = 交易所开盘前 N 分钟（时区 `Asia/Shanghai`，N 走配置）；**哪个交易日** = 不早于今天的下一个交易日 `trading_day`（日历不可用 ⇒ 作业失败并告警，不猜日期）。
  ② **幂等**：键 = `(job_kind=preopen, trading_day)`，重复触发返回既有行、不重跑；跨重启不重复执行。
  ③ **审计写哪里**：写 `run.run_evidence`（新增 `kind=premarket_job`，同批改 `internal/queue/ddl.go` 的词表与 `ddl_test.go` 白名单），**不建第二本账**；一行记 `trading_day` / 触发时点 / 结论三态 / 原因。
  ④ **失败与降级**：作业失败或缺数据 ⇒ 调用 core 的盘前降级入口，把 `conservative_default` 落成当日生效；core 入口不可用 ⇒ 告警（`SkillAlarm` 通道）+ 结论 `failed`，**不得静默放行**。
  ⑤ **判据**：`go test ./internal/queue -run TestPreOpenJob -v`（交易日判定 / 幂等重放 / 缺日历即失败 / 降级入口不可用时告警）。
- **④ 约束与非目标**：不在本仓定义降级乘数或风控规则（归 core `pkg/risk`）；不读 core 的 `quant.*` / `risk.*` 表（服务间只走 HTTP）；不新增第二套调度器；不改 `run.backtest_jobs` 等既有表的结构；不把「未按时运行」记成成功。
- **⑤ 验收**：上面 ⑤ 的测试真跑绿；审计行可读回（`kind=premarket_job`）；无 DB 的用例按仓内约定 SKIP 并点名 `ORCHESTRATION_TEST_DSN` 缺失。
  - **真栈一轮（2026-12-16，缺数据 ⇒ `degraded`）✅**：隔离 orchestration `a58807f` + 隔离 core `800e48c` + QA data-service，
    探针 `999999.SH` 无数据 ⇒ 作业结束日志 `preopen: 2026-12-16 conclusion=degraded recorded`，
    `run.run_evidence` 1 行（`kind=premarket_job`、`subject_id=preopen:2026-12-16`、`conclusion=degraded`、
    `posture=halt`、`cap_multiplier=0`、`threshold_set_version=ts-2026-12-policy-v1`、`post_max_position_weight=0`）。
  - **读回一致 ✅**：`GET /api/runs/premarket/2026-12-16` 200，`evidence_id` 与库内行一致、`degradation` 字段与决策一致。
  - **重启幂等 ✅**：同库同参数同 `trading_day` 重启 orchestration 重跑，`run.run_evidence` 仍为 1 行。
- **⑥ 边界**：`internal/queue`（作业 + DDL 词表）、必要的读面与用例、本台账；core 侧入口已在 core 仓落地。
- **依赖 core 提供什么入口**：**已满足（2026-12-16）**——core 提供 `POST /api/risk/overnight_degrade` 并把
  `internal/repoguard/governance_overnight_unwired_test.go` 的「零生产调用点」改为接线断言。

> **🔍 2026-12-16 收口核验（docs-governance，只改文档；当时状态保持 🔶，该卡点同日已由 QA 真栈解除）**：当时本条
> **不转 ✅ 的唯一原因是 ④ 的 `degraded` 真栈结论不可达**，且该阻塞在**本仓之外**——真 core 503 `overnight_degrade_disabled`、
> 隔离 core 409 `overnight_not_configured`（risk 快照无 `overnight_budget` 族、该族未校准不可 active）。其余 4 条真栈腿与
> 「真实环境一轮证据行」为 QA 宿主侧自述（`~/qa-evidence/2026-12-16/06-premarket-job-acceptance.log`），不在当时沙箱，
> 曾未独立核验；本仓内可核部分已复跑：`go test ./internal/queue -run TestPreOpenJob -count=1` 绿，
> `internal/queue/preopen{,_probe,_http}.go` 与 `internal/httpapi/evidence.go` 的读回面均在。
> 当时的重开条件（risk `overnight_budget` 阈值集校准并允许启用 + core 打开 `governance.overnight_degrade.enabled`）
> 已由同日 QA 真栈的一轮 `degraded` 证据行满足（payload 带 `threshold_set_version=ts-2026-12-policy-v1`），本条随之转 ✅。
> 子单 `ORCH-V32-P3-PREMARKET-READBACK` 保持已归档 ✅。

> **收口记录（2026-12-16）**：QA 真栈补齐 ④ 后本条转 ✅ 并由活跃层移入本节。收口核对：① 真栈 5/5
> （交易日判定 / 提前量 / 幂等重放 / 降级不可用 `failed` / 缺数据 `degraded`）；② 六字段 ⑤ 补「真栈一轮 / 读回一致 /
> 重启幂等」三行（见上）；③ 原「未验证」四条逐条核对，无遗留属实项；④ 子单 `ORCH-V32-P3-PREMARKET-READBACK`
> 保持已归档 ✅、未动。本批零代码、零 DDL、零 contracts 变更；同批订正 `AGENTS.md` 盘前作业现状句与
> `docs/TASKS.md` frontmatter / §一 摘要。
