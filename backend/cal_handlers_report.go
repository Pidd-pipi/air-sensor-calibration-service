package main

import "net/http"

// calibrationsStatsHandler 返回统计快照；每次基于一致快照重新聚合。
func calibrationsStatsHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats, err := svc.Stats(r.Context())
		if err != nil {
			opsJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		opsJSON(w, http.StatusOK, stats)
	}
}

// calibrationsReportHandler 返回校准报告；sink 出错时以 5xx 上报，不得回空 200。
func calibrationsReportHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		report, err := svc.Report(r.Context())
		if err != nil {
			opsJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		opsJSON(w, http.StatusOK, report)
	}
}
