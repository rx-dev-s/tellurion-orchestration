---
status: active
last-verified: 2026-12-16
verified-by: 2026-12-16 台账收口核验（docs-governance，只改文档）：`ORCH-V32-P3-PREMARKET-JOB` 独立核验后**状态维持 🔶**——本仓内可核部分已复跑（`go test ./internal/queue -run TestPreOpenJob -count=1` 绿；`preopen.go` / `preopen_probe.go` / `preopen_http.go` / `evidence_premarket.go` / 读回面均在），真栈 4/5 与真实证据行只到 QA 宿主日志（未独立核验），④ `degraded` 真栈不可达的卡点在 risk `overnight_budget` 未校准（本仓之外）；同批按事实订正「core 同步腿幂等落库」指针（core `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST` 已 ✅ 归档，本仓发键行为不变、无需改动）。此前：2026-12-16 `ORCH-V32-P3-PREMARKET-JOB` 真栈验收（QA 隔离栈，只改文档）：真 core :8085 + 真 data :8081 + 真 QA PG + 真交易日历（先经真 data-service 的 sync job 用 Tushare `trade_cal` 补齐 2026 全年日历、`600000.SH` 日线补到 2026-12-15），隔离 orchestration（本仓 `01becc7` 构建）`-preopen-enabled` 实跑：交易日判定 `2026-12-16` ✅、提前量（`before-open=30m` 未到点无行/读回 404；`6h` 到点落 `healthy`）✅、幂等重放（重启再 tick 仍 1 行 `evidence_id=22520e06a251a30d611591e9ba9bf824`）✅、降级不可用 `failed`（`000001.SZ` no_data → 真 core 503 → 告警 `preopen_degrade_unavailable` + `failed` 行 `b3edcef2a1aecceb4528dacc426359dd`）✅、共享 QA `tellurion` 库真实证据行 `healthy`（`5339ad185b0d7561de83f95c6c87f15e`）并由部署版读回 `GET /api/runs/premarket/2026-12-16` 200 ✅；**唯一 🔶**：缺数据 `degraded` 真栈不可达（真 core 503 `overnight_degrade_disabled`；隔离 core 开 governance 后 409 `overnight_not_configured`——risk 快照无 `overnight_budget` 族，该族未校准不可 active）。证据 `~/qa-evidence/2026-12-16/06-premarket-job-acceptance.log` + `06a-premarket-data-refresh.log`。此前：2026-12-16 台账归档（docs-governance，只改文档）：子单 `ORCH-V32-P3-PREMARKET-READBACK`（✅ 2026-12-16）原文逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) 并补索引行（保留原 `<a id>` 锚），主单 `ORCH-V32-P3-PREMARKET-JOB` 仍留活跃层并保留 ✅ + 🔶 与归档指针。此前：2026-12-16 `ORCH-V32-P3-PREMARKET-READBACK` 落账 + 真数据探针接线（读回面端点 + `HTTPPreOpenProbe` + 单测 + 文档）；此前 2026-12-16 台账瘦身（docs-governance，只改文档）：已收口条目（`ORCH-V27-WFA-SPLIT-SINGLE-SOURCE`、v2 实现设计三单说明、`ORCH-V3-M3A/B/C`、`ORCH-V3-M4-MODEL-EVAL`、`ORCH-V3-M0-RESEARCH-LEDGER`、`ORCH-V2-V43-P5-REPORT-EVIDENCE`、`ORCH-CI-GATES`、`ORCH-V2-P1A-REPLAY-JOB` / `ORCH-V2-P1C-CORRELATION-EVIDENCE`、`ORCH-TEST-PROMOTION-REVIEW-RED`，以及 ❌ 关闭的 `ORCH-V2-SKILL-EVENT-TRIGGER-CLOSE`）连同所在分节标题逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)，索引补 6 行、标题上方补 `<a id="<ID>">` 锚；活跃层只剩 `ORCH-V32-P3-PREMARKET-JOB`（✅ 已接线 + 🔶 两项未验证）与 `I-V43.P2`（⏸）两条。此前：2026-12-16 `ORCH-EVIDENCE-DEDUPE-UNIQUE-INDEX` 落账（真库查重 0 重复后建 `run_evidence_actual_vs_expected_idem_uidx` / `run_evidence_revalidation_trigger_idem_uidx` 两条部分唯一索引 + 撞键回读；真库 PG 腿与并发用例全绿；全仓唯一红仍是既有 `ORCH-TEST-PROMOTION-REVIEW-RED`）；此前：2026-12-16 `ORCH-V32-P3-PREMARKET-JOB` 立单（只改文档）：按设计 §3 `I-V32.P3` 新立盘前固定时点作业条目（作业 = `preopen` / 交易日 = 开盘前时点所属的下一个交易日 / 审计写 `run.run_evidence(kind=premarket_job)` / 依赖 core 提供盘前降级应用入口），标 ⏸ 挂起并写明重开条件（core 入口不存在即不施工）；同批把台账里「core 同步腿的幂等落库」指针改指 core 新条目 `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST`。此前：2026-12-16 `ORCH-I-V43-P2-CLOSE` 台账处置（只改文档、不动归档）：孤儿条目 `I-V43.P2`「参数包执行宿主」由「等本单收口后另立单」改为 **⏸ 挂起 + 重开条件**（与 strategy `STRATEGY-V2-W5-V43-STAGE-GATE` 同源：`V2ParameterPackRef` 无生产者、`I-V42.P1~P3` 判定口径未落地；该单策略腿 2026-12-16 已并入 core 母单 `CORE-V2-GATES-UNWIRED`，母单仍 ⏸），不立单、不写成待办；此前：2026-12-15 `ORCH-V2-V43-P5-REPORT-EVIDENCE` 收口 ✅（B3 落点 core 已完成：PR #18 / merge `1a5535b`，core 台账 `CORE-V2-V43-P5-REPORT-EVIDENCE` ✅ 2026-12-15；本仓 B1/B2 已于 2026-12-01 落，原文移入归档「2026-12-15 收口」节）；此前：2026-12-15 `ORCH-V2-SKILL-EVENT-TRIGGER-CLOSE` 落账（事件触发技能条按已确认口径 **❌ 关闭**：不做本仓事件源 / 不校验事件身份，事件侧由调用方带幂等键走既有 `POST /api/runs/skills` 显式提交；只改文档，`internal/queue` / DDL / schema 零变更；理由与运维约定见该条，ADR 0006 补一条「外部替代做法」补记）；此前：2026-12-15 `ORCH-TEST-PROMOTION-REVIEW-RED` 收口 ✅（既有红判定为**用例期望过期**而非实现漂移：例外到期由 service 按真实时钟判，httpapi 装配 `promotion.New` 不注入时钟，用例死写的 `2026-12-14` 在次日翻成过去 ⇒ 改为 `now±24h` 相对时刻，断言口径不变；判据 `go test ./internal/httpapi -run TestPromotion -v` 4 条 PASS + 全仓 `go test ./...` 绿 + 覆盖率 total 56.9% ≥ 门 51%；原文与收口记录移入 [`archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)）；此前：2026-12-14 ADR-054 D5 追踪接线（`newMux` 外层包 `otel.Handler`）并登记既有红 `ORCH-TEST-PROMOTION-REVIEW-RED`；此前：2026-12-07 `ORCH-V3-M0-EXIT4-LEGACY-UNFROZEN-MARK` 落账（旧读面 registration 标记：七处读面 + 保守 legacy + reason 词表）；同日 `ORCH-V3-M0-C3-REAL-REPLAY` 落账（真实 core WFA replay：OOS 证据生产端点 + 真栈 e2e 腿 + 四条破坏验证；M0 条目「剩余 ②」转已落，并登记成本口径缺口）；此前：2026-12-07 `ORCH-V3-M0-C1-OWNER-INTEGRATION` 落账（真实 owner 联调：cmd 装配补齐、登记对拍、replay 票池解析门 + `stock_pool` 注入；M0 条目「剩余 ①」转已落）；此前：2026-12-04 `ORCH-V2-P2D-SKILL-EXEC`（`I-V40.P3`）收口 ✅（技能宿主执行全套判据真跑：`internal/queue` / `internal/coreskill` / `internal/httpapi` 技能用例 + 7 条真库 PG 技能用例 + 全量 `go build ./... && go vet ./... && go test ./...` 全绿；两条破坏验证：禁用重试耗尽分支 ⇒ `attempts_exhausted` 子用例红、移除耗尽告警 ⇒ `alarm events = 0` 红，还原后复绿；原文 / 判据输出 / 收口记录移入 [`archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)）；此前：2026-12-01 `ORCH-V2-P1D-GRID-BUDGET`（`I-V24.P6`）收口 ✅（新增 `POST /api/runs/grid` + `plan.PlanGrid` 预算硬闸 + `queue.ReuseIndex` / `CacheCompleter` 结果复用；判据 `go test ./internal/plan -run TestPlateauBudget -v` 真跑；原文与施工记录移入 [`archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)）；此前：2026-11-30 `X-CI-RACE-STATICCHECK` 收口 ✅（CI `-race` 存量红：自 2026-11-13 `ORCH-CI-GATES` 起连续 9 次 push 红在同一处——`TestConcurrentClaimsNeverHandOutTheSameRowTwice` 的 `close(seen)` 与在飞 `seen <-` 并发；修同步逻辑 = `WaitGroup` 收齐发送方后再 close、并以 `close(start)` 闸门替掉 2ms sleep 错峰，断言未动；同批核对 `Staticcheck` 步这 9 次均 `skipped`，独立实跑 v0.8.2 为 0 finding ⇒ 未掩盖静态问题；证据见归档「2026-11-30 收口」节）；此前：2026-11-30 `ORCH-V2-P1C-CORRELATION-EVIDENCE` 收口 ✅ + 同日口径澄清补记（上游失败也留痕：新增第八张表 `run.evidence_attempts` + `GET /api/runs/{id}/evidence-attempts`，证据表只装上游原文；502 报文带 `attempt_id`，留痕写不进去 ⇒ 500 `evidence_attempt_not_stored`；理由见 ADR 0002 补记）；此前：2026-11-30 `ORCH-V2-P1C-CORRELATION-EVIDENCE` 收口 ✅（新增 `POST /api/runs/jobs/{id}/correlation-evidence` + `internal/correlation` 薄客户端；证据 `kind=correlation` 原样存请求参数与上游响应原字节；上游失败 / 4xx / 缺 `method_version` ⇒ 502 + 上游码、不写证据、不落默认通过；`pass` 仅作原始字段存，代码无采纳/淘汰分支；原文与施工记录已移入归档「2026-11-30 收口」节）；此前：2026-11-30 `ORCH-V2-P1A-REPLAY-JOB` 收口 ✅（新增重放任务类型 `POST /api/runs/replays` + 证据表 `run.run_evidence` + `GET /api/runs/{id}/evidence`；判据 = `run_spec_hash` + `dataset_snapshot_hash` + `seed`，`data_version` 只原样存；子 run `max_attempts=1` 不静默重试；原文与施工记录已移入归档「2026-11-30 收口」节）；此前：2026-11-30 ODR-075 落账并细化（C-2 已裁「入 hash」⇒ `ORCH-V2-P1A-REPLAY-JOB` ⬜；P1c 拆出 `ORCH-V2-P1C-CORRELATION-EVIDENCE` ⬜（只调用 analytics 端点并存证、不解释 `pass`）；影子 / 前瞻 paper 不立项——P2b 未触发）；此前：2026-11-13 `ORCH-CI-GATES` 收口 ✅——CI 起 `postgres:16` service + `pg_isready`、job 级注入 `ORCHESTRATION_TEST_DSN`（临时库 `tellurion_orchestration_test`，非部署库），库侧 **15 条**用例由 SKIP 转 PASS（带 DSN 168 PASS/0 SKIP，无 DSN 153 PASS/15 SKIP；单内「4 条」为旧口径，已按实测改正），迁移走 `internal/pgstore` 内嵌 DDL（CI 不另设迁移步）；覆盖率门 **51%** = 隔离 PG 实测 **56.4%** 取整 56 - 5，漏配 DSN 时实测 43.0% < 51 直接红，单文件最大影响 3.4 点（`internal/httpapi/workers_test.go` ⇒ 53.0%）故 5 点余量按防累计漂移定位；此前：2026-11-13 五角审查档 4 立单（只立单不施工）——新立 `ORCH-CI-GATES`；此前：2026-11-12 `X-DEP-BUMP-CONSUMERS` 回补 `govulncheck` 门（首轮 `d093481` 只升 pin 未加门，`4a7112c` 补 CI 步并真做降版破坏验证）；ORCH-RATELIMIT ✅（按调用方身份令牌桶 + 所有 429 带 Retry-After；鉴权先于限流、探针豁免；真做破坏验证后还原复绿；正文与施工记录已移入归档）；2026-11-11 全面审查 W7 台账立单（A5 授权）——新立 1 条六字段单（`ORCH-RATELIMIT`），证据坐标引 ODR-069（`tellurion-docs:docs/archive/odr/`）；本轮只立单不修复。此前 QT-44 ✅（2026-11-10：X0 生产者 `analysisartifact.identityBody` → `POST /api/runs/jobs/{id}/artifacts` 真 run 写入三 hash；R5 鉴权由 SVC-ORCH-G2 ④ 补齐；worker 生产装配以真引擎 + 真行情 batch/walkforward 跑通；本仓零 import core 实测零命中；⑤-2 计数分歧为已登记代裁，待主任追认）；SVC-ORCH-G3 ✅（2026-11-10 收口：真栈真引擎 + 真行情跑通 batch 2 子 run 与 walkforward 1 窗 2 段，父记录双 `completed`、子结果含真实 metrics/`portfolio_values`；同轮取证 ⑤-1/⑤-2；⑤-3 为已登记代裁，待主任追认）；SVC-ORCH-G3 ⑤-4 取证（2026-11-10：真 orchestration 进程 + 真 PG 的 batch 2 子 run 与 walkforward 3 窗 / 6 段同轮 PASS，`go test ./internal/orchestrationworker -count=1 -v` EXIT=0；破坏验证真做真还原；该腿 runner 为 echoRunner）；SVC-ORCH-G1 ✅（2026-11-09：`contracts v0.9.0` 远端可解析、claim/provenance/父作业请求改引 `contracts/run`、逐字节 golden 三条、core 客户端与 analytics 调用方同批收编、全量 R5 16 条路由 service 角色 + 路由普查守卫）；SVC-ORCH-G4 ✅；SVC-ORCH-G2 ✅
---

# TASKS — tellurion-orchestration 未完成项

> **归档说明（2026-11-11）**：本文件已瘦身为「只装未做的事」。2026-11-10 及以前已收口（✅）的任务原文、施工记录、验收输出与破坏验证，已逐字移入 [`docs/archive/tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；2026-12 收口的移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)。两份归档顶部都有「检索索引」表（ID / 标题 / 收口日期 / commit / 证据链接）。检索：`grep -n "<任务ID或commit>" docs/archive/tasks-archive-2026-*.md`。
>
> 状态：`⬜ 待做` / `🔶 进行中` / `⛔ 阻塞（有未解除前置）` / `⏸ 挂起（外部依赖或已裁决暂不实施；**不计入开放项**，重开须另立单并满足该条「重开条件」）` / `❌ 关闭（已裁决不做或由外部做法替代；**不计入开放项**，重开须另立单并写明「谁变了」）` / `✅ 完成（附日期，随即移入归档）`

## 一、未做 / 挂起 / 外部依赖

> 本节 = **两条**：`ORCH-V32-P3-PREMARKET-JOB`（🔶 进行中：作业与探针已接线并合并（PR #14 / merge `0ec6329`）+ 2026-12-16 真栈验收 4/5 + 真实环境证据行已验；仅缺「缺数据 ⇒ `degraded`」一条真栈证据行、卡在 risk 校准门禁，故留在活跃层）与 `I-V43.P2` 参数包执行宿主（⏸）；其子单 `ORCH-V32-P3-PREMARKET-READBACK`（✅ 2026-12-16）原文已逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)，主单保留指针。2026-12-16 台账瘦身：已收口条目（`ORCH-V27-WFA-SPLIT-SINGLE-SOURCE`、v2 实现设计三单、`ORCH-V3-M3A/M3B/M3C`、`ORCH-V3-M4-MODEL-EVAL`、`ORCH-V3-M0-RESEARCH-LEDGER`、`ORCH-V2-V43-P5-REPORT-EVIDENCE`、`ORCH-CI-GATES`、`ORCH-V2-P1A-REPLAY-JOB` / `P1C-CORRELATION-EVIDENCE`、`ORCH-TEST-PROMOTION-REVIEW-RED`，以及 ❌ 关闭的`ORCH-V2-SKILL-EVENT-TRIGGER-CLOSE`）原文逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)。

#### `ORCH-V32-P3-PREMARKET-JOB` ｜ 盘前固定时点作业（`I-V32.P3`，验收 `E-V32-2`）[P1] 🔶 进行中（2026-12-16：作业与探针已接线并合并（PR #14 / merge `0ec6329`）；仅剩「缺数据 ⇒ `degraded`」一条真栈证据行未拿到，见正文 ④ 与「未验证」）

> 子单：读回面 = [`ORCH-V32-P3-PREMARKET-READBACK`](archive/tasks-archive-2026-12.md#orch-v32-p3-premarket-readback)（✅ 2026-12-16，原文已归档；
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
    - **④ 缺数据 ⇒ `degraded` 🔶 真栈不可达（阻塞，如实登记）**：真 core 默认 `governance.overnight_degrade.enabled=false`
      ⇒ 直调 `POST /api/risk/overnight_degrade` 得 `503 overnight_degrade_disabled`；另起隔离 core 置
      `GOVERNANCE_OVERNIGHT_DEGRADE_ENABLED=true` + 指向隔离 risk（同款二进制、fresh 库 seed 出厂 4 族规则）⇒
      `409 overnight_not_configured`（快照无 `overnight_budget` 家族；该族按 risk 侧 `RISK-V2-W1-RULE-CONTRACT-EXT`
      「未校准拒绝启用」门禁不可 active）⇒ 真栈今天无法产出 `degraded` 结论，缺数据只会落 `failed`。
      **重开条件**：risk 侧完成 `overnight_budget` 阈值集校准并允许启用 + core 打开 `governance.overnight_degrade.enabled` 后补跑一条 `degraded` 证据行。
    - **⑤ 降级不可用 ⇒ `failed` ✅**：探针符号 `000001.SZ`（窗口内无 bar ⇒ `ohlcv:000001.SZ:no_data`）⇒ 调真 core 503 ⇒
      告警 `preopen_degrade_unavailable` + 证据行 `conclusion=failed`（`reason` 含 503 / `overnight_degrade_disabled`，
      `evidence_id=b3edcef2a1aecceb4528dacc426359dd`），读回 200 同一行。
    - **真实环境一轮证据行 ✅**：共享 QA `tellurion` 库 `run.run_evidence` 落 `kind=premarket_job`、`conclusion=healthy`
      1 行（`subject_id=premarket_job:preopen:2026-12-16`、`evidence_id=5339ad185b0d7561de83f95c6c87f15e`）；部署版 orchestration
      `GET http://10.43.121.209:8088/api/runs/premarket/2026-12-16`（service 真 JWT）⇒ 200 同一行（`payload_hash` 一致）。
  - **🔶 未验证（如实登记）**：① 探针真实环境已跑（见上）；探针不识别停牌（最新 bar 不到上一交易日 ⇒ stale ⇒ 保守降级）；
    ② 缺数据 `degraded` 结论真栈不可达（见上，已知阻塞）；③ 读回面已由子单落地（`GET /api/runs/premarket/{trading_day}`，
    真栈读回已验）；④ `-preopen-missing-inputs` 静态占位已删除（防止静态配置冒充「已探明」），静态探针仅保留给测试 / 维护窗口。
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
- **⑥ 边界**：`internal/queue`（作业 + DDL 词表）、必要的读面与用例、本台账；core 侧入口已在 core 仓落地。
- **依赖 core 提供什么入口**：**已满足（2026-12-16）**——core 提供 `POST /api/risk/overnight_degrade` 并把
  `internal/repoguard/governance_overnight_unwired_test.go` 的「零生产调用点」改为接线断言。

> **🔍 2026-12-16 收口核验（docs-governance，只改文档；状态保持 🔶）**：本条**不转 ✅ 的唯一原因是 ④ 的
> `degraded` 真栈结论不可达**，且该阻塞在**本仓之外**——真 core 503 `overnight_degrade_disabled`、隔离 core 409
> `overnight_not_configured`（risk 快照无 `overnight_budget` 族、该族未校准不可 active）。其余 4 条真栈腿与
> 「真实环境一轮证据行」均为 QA 宿主侧自述（`~/qa-evidence/2026-12-16/06-premarket-job-acceptance.log`），
> 不在本沙箱，**未独立核验**；本仓内可核部分已复跑：`go test ./internal/queue -run TestPreOpenJob -count=1` 绿，
> `internal/queue/preopen{,_probe,_http}.go` 与 `internal/httpapi/evidence.go` 的读回面均在。
> 重开（补一条 `degraded` 证据行）条件不变：risk `overnight_budget` 阈值集校准并允许启用 + core 打开
> `governance.overnight_degrade.enabled`。子单 `ORCH-V32-P3-PREMARKET-READBACK` 保持已归档 ✅。

#### `I-V43.P2` 参数包执行宿主 ⏸（2026-12-16 复核；**不是待办**）

**参数包执行宿主 `I-V43.P2`** ⏸ 挂起（2026-12-16 复核；**不是待办**）
  - **裁决**：不立单。V2 参数包在本仓与 strategy 侧都没有生产者——strategy `STRATEGY-V2-W5-V43-STAGE-GATE` 的 `EvaluateV2Gate` 维持 `not_evaluated`（2026-12-15 `CORE-V2-GATES-UNWIRED` 复核；该单**策略腿**已于 2026-12-16 并入 core 母单 `CORE-V2-GATES-UNWIRED`，母单仍 ⏸），`V2ParameterPackRef` 无生产者、`I-V42.P1~P3` 的判定口径未落地；v2 实现设计 §1 `I-V43.P2` 的原话是「无参数包 ⇒ 不可判、保持原级」，本仓不发明参数包、也不定义判定口径。
  - **重开条件（与 strategy V43 同源）**：出现 **V2 参数包身份**（`V2ParameterPackRef` 有生产者）**且** 判定口径（质量 / 可解释 / 校准，`I-V42.P1~P3`）落到可执行的冻结口径；两条同时成立才另立单，先写判据再施工。缺任一条维持挂起，不开工。
  - **不做的**：不在本仓造参数包 / 不 mock 参数包 / 不定义 V2 判定阈值（归 `I-V42`）；`ORCH-V2-P2D-SKILL-EXEC` 的收口不构成本条前置（技能宿主执行 ≠ 参数包执行宿主）。
> **core 同源腿指针**：**core 同步腿的幂等落库**（`quant.idempotency_keys` 唯一键）——**core 已于 2026-12-16 落库并收口**
> （`tellurion:docs/TASKS.md` 的 `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST` ✅ 已归档；core PR #40 建 run 同事务写键、真库 / 并发腿由 CI run `49617216588` 验证）。
> 本仓按 core 的幂等入口发键，落库与否由 core 侧决定，**本仓无需改动、也不代做**；本行原先记的「⏳ 待实现 / 本仓 pin 的版本包含它」
> 已按事实订正（core 走 HTTP 服务，不涉及本仓 pin）。

## 二、跨仓指针（不在本仓，勿双写）

| 事项 | 去哪 |
|---|---|
| 执行侧契约与闸门 | `tellurion:docs/TASKS.md` |
| 编排 wire 契约 | `tellurion-contracts:docs/TASKS.md` |
| 分析服务调用面 | `tellurion-analytics:docs/TASKS.md` |

## 维护本文件

- **新增单**：写全六字段；六字段里必须显式引用**冻结契约的路径与节号**（契约仓的包路径、设计文档的节号），不许写"参考相关实现"。
- **派工前先证伪前提**：读码核对工单写的前提；不符就停下回报 + 给拆法，不硬做、不扩范围。
- **跨仓引用写 `repo:path`**（如 `tellurion:docs/TASKS.md`），不做可点击相对链接。
- **顺序纪律**：同一波次内撞同一批文件的单按单号串行，一单一 commit。
