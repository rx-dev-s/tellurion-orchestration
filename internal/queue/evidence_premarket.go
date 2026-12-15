package queue

// `kind=premarket_job` 的载荷形状与入账校验（E-V32-2 / I-V32.P3）。
//
// 一行 = 一次盘前作业的结论证据。必填坐标：「哪个交易日 / 何时触发 / 结论三态」；
// 降级时附 core 返回的保守上限决策（posture / 乘数 / 阈值集版本 / 降后上限）。
//
// 结论三态（闭集，未列取值一律拒）：
//   - `healthy`  —— 数据齐备，未降级（`applied=false` / `posture=none`）；
//   - `degraded` —— 缺数据 / 作业失败，已按 core 入口把 `conservative_default`
//     落成当日保守上限（`applied=true`）；
//   - `failed`   —— 判不了且**无法**通过 core 入口降级（入口不可用 / 被拒），
//     必须已在告警通道留痕；绝不能记成 healthy（「没跑」不等于「正常」）。
//
// 主体坐标自洽：`subject_id` 必须等于由 `job_kind` + `trading_day` 派生的幂等键
// （`premarket_job_id`），写入侧比对——「这条证据说的是哪一天的盘前结论」不靠猜。

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// 盘前作业结论三态。
const (
	PreOpenConclusionHealthy  = "healthy"
	PreOpenConclusionDegraded = "degraded"
	PreOpenConclusionFailed   = "failed"
)

// premarketJobKind 是盘前作业的 job_kind（与 core 入口、幂等键同一取值）。
const premarketJobKind = "preopen"

// PremarketJobID 是盘前作业的幂等键 / 证据主体 id：`preopen:<trading_day>`。
//
// 与「作业幂等键 = (job_kind, trading_day)」等价：job_kind 今天固定 preopen，
// 拼进字符串只是为了主体 id 自身可读、可被 SQL 直接按前缀查。
func PremarketJobID(tradingDay string) string {
	return premarketJobKind + ":" + strings.TrimSpace(tradingDay)
}

// validatePremarketJobPayload 钉住盘前结论证据的必填坐标。
func validatePremarketJobPayload(subjectID string, obj map[string]json.RawMessage) error {
	if err := requireText(obj, "job_kind"); err != nil {
		return err
	}
	if got := textValue(obj, "job_kind"); got != premarketJobKind {
		return fmt.Errorf("%w: job_kind must be %q, got %q", ErrInvalidInput, premarketJobKind, got)
	}
	if err := requireText(obj, "trading_day"); err != nil {
		return err
	}
	tradingDay := textValue(obj, "trading_day")
	if _, err := time.Parse("2006-01-02", tradingDay); err != nil {
		return fmt.Errorf("%w: trading_day must be YYYY-MM-DD, got %q", ErrInvalidInput, tradingDay)
	}
	if err := requireText(obj, "triggered_at"); err != nil {
		return err
	}
	if _, err := time.Parse(time.RFC3339, textValue(obj, "triggered_at")); err != nil {
		return fmt.Errorf("%w: triggered_at must be RFC3339, got %q", ErrInvalidInput, textValue(obj, "triggered_at"))
	}
	if err := requireText(obj, "conclusion"); err != nil {
		return err
	}
	conclusion := textValue(obj, "conclusion")
	switch conclusion {
	case PreOpenConclusionHealthy, PreOpenConclusionDegraded, PreOpenConclusionFailed:
	default:
		return fmt.Errorf("%w: conclusion must be one of [%s %s %s], got %q",
			ErrInvalidInput, PreOpenConclusionHealthy, PreOpenConclusionDegraded, PreOpenConclusionFailed, conclusion)
	}
	// reason 允许空串（healthy 时无原因），但键必须在：读侧不用猜「没有」与「空」。
	if err := optionalText(obj, "reason"); err != nil {
		return err
	}
	// 主体自洽：subject_id 必须等于 preopen:<trading_day>。
	if want := PremarketJobID(tradingDay); strings.TrimSpace(subjectID) != want {
		return fmt.Errorf("%w: subject_id %q does not match premarket job id %q",
			ErrInvalidInput, subjectID, want)
	}
	// degraded 必须带降级事实；healthy / failed 不得伪装成已降级。
	if conclusion == PreOpenConclusionDegraded {
		for _, key := range []string{"posture", "threshold_set_version"} {
			if err := requireText(obj, key); err != nil {
				return fmt.Errorf("%w: degraded conclusion requires %s", ErrInvalidInput, key)
			}
		}
		if err := requireNumber(obj, "cap_multiplier"); err != nil {
			return err
		}
		if err := requireNumber(obj, "post_max_position_weight"); err != nil {
			return err
		}
	}
	return nil
}
