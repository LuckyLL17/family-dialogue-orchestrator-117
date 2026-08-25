package api

import "net/http"

var task apiAction

func init() {
	task = func(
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
		taskID := pathID(r.URL.Path, "/api/v1/tasks/")
		v, err := a.tasks.Get(taskID)
		if err != nil {
			a.fail(w, err)
			return
		}
		if v.FamilyID != id {
			a.writeField(
				w,
				http.StatusForbidden,
				"error",
				"无权查看任务",
			)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"task",
			v,
		)
	}
}
