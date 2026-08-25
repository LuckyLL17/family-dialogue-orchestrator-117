package api

import (
	"net/http"
	"strings"
)

var compareTopic apiAction

func init() {
	compareTopic = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		familyID, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		topicID := strings.TrimSuffix(pathID(r.URL.Path, "/api/v1/topics/"), "/compare")
		comparison, err := a.compareSvc.ByTopic(familyID, topicID)
		if err != nil {
			a.fail(w, err)
			return
		}
		result := map[string]any{"comparison": comparison, "source": "confirmed-history"}
		a.write(
			w,
			http.StatusOK,
			result,
		)
	}
}

var compareTheme apiAction

func init() {
	compareTheme = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		familyID, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		theme := strings.TrimSpace(r.URL.Query().Get("theme"))
		if theme == "" {
			a.writeField(
				w,
				http.StatusBadRequest,
				"error",
				"theme 不能为空",
			)
			return
		}
		comparison, err := a.compareSvc.ByTheme(familyID, theme)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(
			w,
			http.StatusOK,
			map[string]any{"comparison": comparison},
		)
	}
}
