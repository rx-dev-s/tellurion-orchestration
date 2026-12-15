package plan_test

// 跨仓折向量对拍（2026-12-01 立；2026-12-15 按 ORCH-V27-WFA-SPLIT-SINGLE-SOURCE 改写）。
//
// 背景：切窗口径已收敛为**单一实现**——core 签发测试窗锁并锁定折清单
//（`OOSLock.Folds`），编排不再本地切窗，children 直接由这些折派生。本仓保留
// `testdata/window_parity.json` 作为 core 折边界的**权威向量**（core 侧同名副本），
// 断言「把这份折向量展开成 children 时，日期逐字节等于折边界」——展开只搬运、不重算。
//
// 局限（如实）：这不再是「两份切窗实现互相对拍」，而是「展开器忠于已锁定的折向量」。
// 真正的切窗对拍在 core 侧（`TestWindowParityWithOrchestration`）；本仓这条保证
// 编排不会在展开阶段私自改日期。

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"tellurion-orchestration/internal/plan"
)

type parityFixture struct {
	Note     string              `json:"note"`
	Calendar []string            `json:"calendar"`
	Cases    []parityFixtureCase `json:"cases"`
}

type parityFixtureCase struct {
	Name        string       `json:"name"`
	TrainDays   int          `json:"train_days"`
	TestDays    int          `json:"test_days"`
	StepDays    int          `json:"step_days"`
	PurgeDays   int          `json:"purge_days"`
	EmbargoDays int          `json:"embargo_days"`
	Folds       []parityFold `json:"folds"`
}

type parityFold struct {
	Fold       int    `json:"fold"`
	TrainStart string `json:"train_start"`
	TrainEnd   string `json:"train_end"`
	TestStart  string `json:"test_start"`
	TestEnd    string `json:"test_end"`
}

// baseSpec 只提供展开器需要的最小对象（展开只替换两键，其余原样透传）。
const baseSpec = `{"strategy":"momentum","start_date":"2000-01-01","end_date":"2000-01-02"}`

func TestWindowParityWithCore(t *testing.T) {
	raw, err := os.ReadFile("testdata/window_parity.json")
	if err != nil {
		t.Fatalf("读对拍基准: %v", err)
	}
	var fx parityFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatalf("解析对拍基准: %v", err)
	}
	if len(fx.Calendar) == 0 || len(fx.Cases) == 0 {
		t.Fatal("对拍基准不能为空（空基准会让用例永远通过）")
	}

	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			if c.PurgeDays == 0 && c.EmbargoDays == 0 {
				t.Fatalf("对拍基准的隔离带合计为 0，不构成有效用例")
			}
			if len(c.Folds) == 0 {
				t.Fatal("基准没有折，无法验证 children 来源")
			}
			// 把 core 的权威折向量折成窗口（展开器的输入就是这些折）。
			windows := make([]plan.Window, len(c.Folds))
			for i, f := range c.Folds {
				windows[i] = plan.Window{
					Index:      f.Fold,
					TrainStart: mustDate(t, f.TrainStart),
					TrainEnd:   mustDate(t, f.TrainEnd),
					TestStart:  mustDate(t, f.TestStart),
					TestEnd:    mustDate(t, f.TestEnd),
				}
			}
			children, err := plan.ExpandWalkForwardWindows(json.RawMessage(baseSpec), windows)
			if err != nil {
				t.Fatalf("ExpandWalkForwardWindows: %v", err)
			}
			if len(children) != len(c.Folds)*2 {
				t.Fatalf("children = %d, want %d（折数 × train/test）", len(children), len(c.Folds)*2)
			}
			// 每条子 run 的日期必须逐字节等于折边界：展开只搬运，不改口径。
			for i, f := range c.Folds {
				train := specMap(t, children[2*i].Request)
				test := specMap(t, children[2*i+1].Request)
				if string(train["start_date"]) != `"`+f.TrainStart+`"` || string(train["end_date"]) != `"`+f.TrainEnd+`"` {
					t.Fatalf("fold %d train = %s..%s, want %s..%s",
						f.Fold, train["start_date"], train["end_date"], f.TrainStart, f.TrainEnd)
				}
				if string(test["start_date"]) != `"`+f.TestStart+`"` || string(test["end_date"]) != `"`+f.TestEnd+`"` {
					t.Fatalf("fold %d test = %s..%s, want %s..%s",
						f.Fold, test["start_date"], test["end_date"], f.TestStart, f.TestEnd)
				}
			}
		})
	}
}

func mustDate(t *testing.T, raw string) time.Time {
	t.Helper()
	d, err := time.Parse(plan.DateLayout, raw)
	if err != nil {
		t.Fatalf("基准日期 %q: %v", raw, err)
	}
	return d
}
