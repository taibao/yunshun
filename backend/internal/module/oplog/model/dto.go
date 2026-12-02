package model

import (
	"encoding/json"
	"strconv"
	"time"

	"yunshu/backend/internal/common/audit"
)

// Filter 是日志列表筛选条件。
type Filter struct {
	Keyword   string
	Module    string
	Action    string
	StartTime *time.Time
	EndTime   *time.Time
	Page      int
	PageSize  int
}

// ToLogItem 把实体转为对外日志项。
func ToLogItem(e *OperationLog) audit.LogItem {
	item := audit.LogItem{
		ID:           strconv.FormatUint(e.ID, 10),
		OperatorName: e.OperatorName,
		Module:       e.Module,
		Action:       e.Action,
		Target:       e.Target,
		IP:           e.IP,
		UserAgent:    e.UserAgent,
		CreatedAt:    formatTime(e.CreatedAt),
	}
	if e.AdminUserID != nil {
		s := strconv.FormatUint(*e.AdminUserID, 10)
		item.AdminUserID = &s
	}
	if e.Detail != nil && *e.Detail != "" {
		var detail any
		if err := json.Unmarshal([]byte(*e.Detail), &detail); err == nil {
			item.Detail = detail
		} else {
			item.Detail = *e.Detail
		}
	}
	return item
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(shanghai()).Format("2006-01-02 15:04:05")
}

func shanghai() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}
