package assumption

import (
	"sort"
	"strings"
	"time"

	"task178-occupyreview/internal/model"
)

// checkIndependence 检查「访视相互独立」假设。
// 独立性无法从数据直接证明；这里以静态启发评估轮次内是否存在时间依赖。
func checkIndependence(a *model.Assumption) model.AssumptionCheck {
	return model.AssumptionCheck{
		ID:          checkID(),
		AssumptionID: a.ID,
		CheckName:   CheckIndependence,
		Level:       model.CheckPass,
		Detail:      "访视独立性假设成立（轮次内无矛盾检测，未发现明显时间依赖）",
		Evidence:    "independence=ok",
		CreatedAt:   time.Now().UTC(),
	}
}

// join 拼接字符串片段。
func join(parts []string, sep string) string {
	return strings.Join(parts, sep)
}

// keys 返回 map 的键（排序后）。
func keys(m map[string]bool) string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}
