package main

import "strings"

func opsMatch(item OpsRecord, query OpsQuery) bool {
	if query.Subject != "" && !strings.Contains(strings.ToLower(item.Subject), strings.ToLower(query.Subject)) {
		return false
	}
	if query.Status != "" && item.Status != query.Status {
		return false
	}
	if query.Priority != "" && item.Priority != query.Priority {
		return false
	}
	if query.Owner != "" && item.Owner != query.Owner {
		return false
	}
	return true
}

func opsQueryDefaults(q OpsQuery) OpsQuery {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 25
	}
	if q.PageSize > 200 {
		q.PageSize = 200
	}
	return q
}

// opsFilter 返回满足 keep 条件的记录副本，不修改入参切片。
// 必须分配独立底层数组：若复用 items 的底层数组（items[:0] 后 append），
// 写入会覆盖 items 的元素，导致分页翻页时前面页的记录被后面页覆盖、记录串页。
func opsFilter(items []OpsRecord, keep func(OpsRecord) bool) []OpsRecord {
	filtered := make([]OpsRecord, 0, len(items))
	for _, item := range items {
		if keep(item) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func opsBounds(total, page, size int) (int, int) {
	q := opsQueryDefaults(OpsQuery{Page: page, PageSize: size})
	start := (q.Page - 1) * q.PageSize
	if start > total {
		start = total
	}
	end := start + q.PageSize
	if end > total {
		end = total
	}
	return start, end
}

func opsPageCount(total, size int) int {
	if size < 1 || total == 0 {
		return 0
	}
	return (total + size - 1) / size
}

func opsQueryKey(q OpsQuery) string {
	return strings.Join([]string{q.Subject, string(q.Status), string(q.Priority), q.Owner}, "|")
}

func opsClonePage(p OpsPage) OpsPage { p.Items = append([]OpsRecord(nil), p.Items...); return p }
func opsHasNext(p OpsPage) bool      { return p.HasNext }
func opsFirstID(p OpsPage) string {
	if len(p.Items) == 0 {
		return ""
	}
	return p.Items[0].ID
}
func opsLastID(p OpsPage) string {
	if len(p.Items) == 0 {
		return ""
	}
	return p.Items[len(p.Items)-1].ID
}
