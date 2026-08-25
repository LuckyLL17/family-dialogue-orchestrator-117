package api

import (
	"net/http"
	"strconv"
	"time"
)

type planRequest = struct {
	Days  int    `json:"days"`
	Start string `json:"start"`
}

var topicGuide apiAction

func init() {
	topicGuide = func(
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
		topicID := pathID(r.URL.Path, "/api/v1/topics/")
		topicID = trimSuffix(topicID, "/guide")
		guide, err := a.guides.Build(familyID, topicID)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(
			w,
			http.StatusOK,
			map[string]any{"guide": guide},
		)
	}
}

var safetyCheck apiAction

func init() {
	safetyCheck = func(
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
		var req struct {
			Title  string `json:"title"`
			Prompt string `json:"prompt"`
		}
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		decision := a.safety.Check(req.Title, req.Prompt, a.families.Preference(familyID), a.families.Members(familyID))
		a.writeField(
			w,
			http.StatusOK,
			"decision",
			decision,
		)
	}
}

var pulse apiAction

func init() {
	pulse = func(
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
		days := 30
		if value := r.URL.Query().Get("days"); value != "" {
			days, _ = strconv.Atoi(value)
		}
		a.writeField(
			w,
			http.StatusOK,
			"pulse",
			a.pulseSvc.Build(familyID, days),
		)
	}
}

var getPlan apiAction

func init() {
	getPlan = func(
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
		plan, err := a.plans.Get(familyID)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(
			w,
			http.StatusOK,
			map[string]any{"plan": plan},
		)
	}
}

var generatePlan apiAction

func init() {
	generatePlan = func(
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
		var req planRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		start := time.Now().UTC()
		if req.Start != "" {
			parsed, err := time.Parse("2006-01-02", req.Start)
			if err != nil {
				a.fail(w, err)
				return
			}
			start = parsed
		}
		if req.Days < 0 {
			req.Days = 0
		}
		if req.Days == 0 {
			req.Days = 7
		}
		if req.Days > 14 {
			req.Days = 14
		}
		plan, err := a.plans.Build(familyID, start, req.Days)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(
			w,
			http.StatusCreated,
			map[string]any{"plan": plan},
		)
	}
}

var events apiAction

func init() {
	events = func(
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
		limit := 30
		if value := r.URL.Query().Get("limit"); value != "" {
			limit, _ = strconv.Atoi(value)
		}
		a.write(w, http.StatusOK, map[string]any{"events": a.eventsSvc.Recent(familyID, limit), "counts": a.eventsSvc.CountByKind(familyID)})
	}
}

func trimSuffix(value, suffix string) string {
	for len(value) >= len(suffix) && value[len(value)-len(suffix):] == suffix {
		value = value[:len(value)-len(suffix)]
	}
	return value
}
