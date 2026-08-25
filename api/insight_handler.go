package api

import (
	"f/internal/domain"
	"net/http"
)

var insights apiAction

func init() {
	insights = func(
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
		items, err := a.insightsSvc.Build(familyID)
		if err != nil {
			a.fail(w, err)
			return
		}
		if items == nil {
			items = []domain.ConversationInsight{}
		}
		payload := items
		a.writeField(
			w,
			http.StatusOK,
			"insights",
			payload,
		)
	}
}

var refreshInsight apiAction

func init() {
	refreshInsight = func(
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
		item, err := a.insightsSvc.Generate(familyID, "manual_refresh")
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusCreated,
			"insight",
			item,
		)
	}
}
