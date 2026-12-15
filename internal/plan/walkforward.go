package plan

import (
	"encoding/json"
	"math"
	"time"
)

// WindowConfig 是前向验证的窗口参数（wire 用 snake_case，见
// docs/ARCHITECTURE.md §9.3 的 `WalkForwardParams`）。
//
// 三个长度都是**交易日数**，不是自然日：日历由 data 服务的只读 port 提供
// （本仓不直连 `market.*`，也不自己造日历）。
//
// `PurgeDays` / `EmbargoDays` 是训练段与测试段之间的泄漏隔离带（V-27.P2，
// 2026-12-01 起**必填且合计 ≥1**）：`PurgeDays` 从训练段尾部切除（重叠标签的
// 保护区），`EmbargoDays` 让测试段再往后空出。没有隔离带的滚动前向报告不能当
// 样本外证据，所以这里不接受「没配」也不接受「两项皆 0」。
type WindowConfig struct {
	TrainDays    int
	TestDays     int
	StepDays     int
	MinTrainDays int
	PurgeDays    int
	EmbargoDays  int
}

// Gap 返回训练末尾与测试开头之间必须空出的交易日总数。
func (c WindowConfig) Gap() int { return c.PurgeDays + c.EmbargoDays }

// DefaultWindowConfig 是「窗口字段未提供」时的生效参数：训练 250 / 验证 60 /
// 步长 60 个交易日（MinTrainDays 留 0，由 Normalize 补成 TrainDays/2 = 125）。
//
// **隔离带不在默认值里**：它没有「合理的默认」——`0` 表示「没有隔离带」，而
// 没有隔离带的 WFA 报告不能当样本外证据。默认值只能来自调用方显式给出的
// `purge_embargo`，`Normalize` 对合计 0 一律拒。
//
// 这些数值不是本仓发明的：`tellurion-contracts v0.17.0` 的 AD-5 裁决写明
// 「`nil` = 未提供 ⇒ 引擎按默认（250/60/60），显式 `0` / 负数 ⇒ 400」。切窗本身
// 已归 core（`ORCH-V27-WFA-SPLIT-SINGLE-SOURCE`），但**默认值解析仍在签发前发生在
// 本仓**，所以默认必须落在这里——否则「省略字段」会直接撞上 Normalize 的
// `train_days must be positive`，等于把「未提供」与「填了 0」判成同一种输入，
// 那正是 AD-5 要废止的口径。
//
// 三个长度都显式给出，**不靠零值兜底**：零值恰好是「显式 0」的表示，用它兜底
// 就是「0 = 取默认」换了个写法。
func DefaultWindowConfig() WindowConfig {
	return WindowConfig{TrainDays: 250, TestDays: 60, StepDays: 60}
}

// Normalize 补默认值并校验。MinTrainDays 为空（0）= TrainDays/2，
// 与 core 的 RunWalkForward 一致；StepDays 必须为正——core 里「StepDays==0
// 表示 expanding window」的分支在参数校验之后永远不可达，本仓不复制这段死代码。
func (c WindowConfig) Normalize() (WindowConfig, error) {
	if c.TrainDays <= 0 {
		return c, invalidf("train_days must be positive")
	}
	if c.TestDays <= 0 {
		return c, invalidf("test_days must be positive")
	}
	if c.StepDays <= 0 {
		return c, invalidf("step_days must be positive")
	}
	if c.MinTrainDays < 0 {
		return c, invalidf("min_train_days must not be negative")
	}
	if c.MinTrainDays == 0 {
		c.MinTrainDays = c.TrainDays / 2
	}
	if c.MinTrainDays > c.TrainDays {
		return c, invalidf("min_train_days (%d) exceeds train_days (%d)", c.MinTrainDays, c.TrainDays)
	}
	if c.PurgeDays < 0 {
		return c, invalidf("purge_days must not be negative")
	}
	if c.EmbargoDays < 0 {
		return c, invalidf("embargo_days must not be negative")
	}
	// 隔离带合计 0 = 没有隔离带。这不是「没填」的问题：父作业载荷已由契约的
	// `ParentWalkForwardRequest.Validate` 强制必填，能走到这里还是 0 说明调用方
	// 显式传了 0/0 —— 静默按 0 切窗正是历史缺陷（折间 gap=0 却自称样本外）。
	if c.Gap() < 1 {
		return c, invalidf("purge_days + embargo_days must be >= 1 (没有隔离带的 walk-forward 不能当样本外证据)")
	}
	// 与 core 的 buildWindowsWithGap 同一判据：purge 吃掉整个训练窗 ⇒ 没有
	// 训练样本可拟合，不切窗（core 在这里也是 fail-loud，而不是静默跳过）。
	if c.PurgeDays >= c.TrainDays {
		return c, invalidf("purge_days (%d) must be less than train_days (%d)", c.PurgeDays, c.TrainDays)
	}
	if c.TrainDays > math.MaxInt-c.TestDays {
		return c, invalidf("train_days + test_days overflows")
	}
	return c, nil
}

// ExpandWalkForwardWindows 把**已经确定并锁定**的窗口展开成子 run：每个窗口两条
// （train / test），都从 base_run_spec **原样派生**，只替换 `start_date` / `end_date`。
//
// 窗口从哪来：core 签发的 `OOSLock.Folds`（`ORCH-V27-WFA-SPLIT-SINGLE-SOURCE`）。
// 本仓**不再自己切窗**——切窗的人自己盖的章没有约束力，所以切窗口径只有 core
// 一份，这里只负责把锁定的折展开成可执行子 run，不做任何日历推算。
//
// 不丢 kernel / fill_timing / seed / strategy_params / strategy_ref——这些是
// 同一实验的输入身份，窗口只改时间区间（docs/ARCHITECTURE.md §9.3）。
// 子 run 顺序按窗口升序、窗内 train 在前 test 在后，与父报告的行序一致。
func ExpandWalkForwardWindows(base json.RawMessage, windows []Window) ([]Child, error) {
	baseObj, err := RunSpecObject(base)
	if err != nil {
		return nil, err
	}
	if len(windows) == 0 {
		return nil, invalidf("no walk-forward windows")
	}

	out := make([]Child, 0, len(windows)*2)
	for i := range windows {
		win := windows[i]
		train, err := deriveWindowRun(baseObj, win.TrainStart, win.TrainEnd)
		if err != nil {
			return nil, err
		}
		test, err := deriveWindowRun(baseObj, win.TestStart, win.TestEnd)
		if err != nil {
			return nil, err
		}
		// 两条子 run 各持一份窗口副本：共享指针会让调用方改一个子 run 的
		// 窗口时意外改到另一条。
		trainWin, testWin := win, win
		next := len(out) + 1
		out = append(out,
			Child{Kind: ChildTrain, Index: next, Request: train, Window: &trainWin},
			Child{Kind: ChildTest, Index: next + 1, Request: test, Window: &testWin},
		)
	}
	return out, nil
}

// deriveWindowRun 复制 base 并只替换日期两键。
func deriveWindowRun(base map[string]json.RawMessage, start, end time.Time) (json.RawMessage, error) {
	obj := cloneObject(base)
	obj["start_date"] = jsonString(start.Format(DateLayout))
	obj["end_date"] = jsonString(end.Format(DateLayout))
	return marshalObject(obj)
}
