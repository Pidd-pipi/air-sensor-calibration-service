package main

import "net/http"

// calibrationsReconcileHandler 触发一次全量批量对账。
func calibrationsReconcileHandler(svc *CalibrationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		records, err := svc.ListAll(r.Context())
		if err != nil {
			opsJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		ids := make([]string, 0, len(records))
		for _, rec := range records {
			ids = append(ids, rec.ID)
		}
		results := svc.Reconcile(r.Context(), ids)
		opsJSON(w, http.StatusOK, map[string]any{
			"processed":     len(results),
			"pending_flags": svc.PendingFlags(),
			"results":       results,
		})
	}
}
