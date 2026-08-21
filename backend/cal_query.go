package main

import (
	"net/http"
	"strconv"
	"strings"
)

// ParseCalibrationQuery 从请求解析查询参数。
func ParseCalibrationQuery(r *http.Request) CalibrationQuery {
	q := CalibrationQuery{
		Subject:  strings.TrimSpace(r.URL.Query().Get("subject")),
		Status:   OpsStatus(strings.TrimSpace(r.URL.Query().Get("status"))),
		Priority: OpsPriority(strings.TrimSpace(r.URL.Query().Get("priority"))),
		Owner:    strings.TrimSpace(r.URL.Query().Get("owner")),
		SensorID: strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sensor_id"))),
	}
	if page, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil {
		q.Page = page
	}
	if size, err := strconv.Atoi(r.URL.Query().Get("page_size")); err == nil {
		q.PageSize = size
	}
	return q
}

// Filter 返回满足查询条件的记录副本，不修改入参切片。
// 必须分配独立底层数组：若复用 items 的底层数组（items[:0] 后 append），
// 写入会覆盖 items 的元素，导致分页翻页时前面页的记录被后面页覆盖、记录串页。
func (q CalibrationQuery) Filter(items []OpsRecord) []OpsRecord {
	filtered := make([]OpsRecord, 0, len(items))
	for _, item := range items {
		if matchCalibrationQuery(item, q) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// FilterByOwner 返回指定负责人的记录副本，不修改入参切片。
func (q CalibrationQuery) FilterByOwner(items []OpsRecord, owner string) []OpsRecord {
	filtered := make([]OpsRecord, 0, len(items))
	for _, item := range items {
		if item.Owner == owner && matchCalibrationQuery(item, q) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func matchCalibrationQuery(item OpsRecord, q CalibrationQuery) bool {
	if q.Subject != "" && !strings.Contains(strings.ToLower(item.Subject), strings.ToLower(q.Subject)) {
		return false
	}
	if q.Status != "" && item.Status != q.Status {
		return false
	}
	if q.Priority != "" && item.Priority != q.Priority {
		return false
	}
	if q.Owner != "" && item.Owner != q.Owner {
		return false
	}
	if q.SensorID != "" && item.SensorID != q.SensorID {
		return false
	}
	return true
}
