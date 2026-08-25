package api

import "net/http"

var stats apiAction

func init() {
	stats = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		stats := a.statsSvc.Build(id)
		metrics := a.metrics.Snapshot()
		a.write(
			w,
			http.StatusAccepted,
			map[string]any{"stats": stats, "metrics": metrics},
		)
	}
}
