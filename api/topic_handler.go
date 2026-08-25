package api

import (
	"net/http"
	"time"
)

var generateTopic apiAction

func init() {
	generateTopic = func(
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
		t, err := a.topics.Generate(id, time.Now().UTC())
		if err != nil {
			a.fail(w, err)
			return
		}
		a.metrics.Topic()
		a.writeField(
			w,
			http.StatusCreated,
			"topic",
			t,
		)
	}
}

var todayTopic apiAction

func init() {
	todayTopic = func(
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
		t, err := a.topics.Today(id, time.Now().UTC())
		if err != nil {
			a.fail(w, err)
			return
		}
		responses, err := a.answers.List(id, t.ID)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(
			w,
			http.StatusOK,
			map[string]any{"topic": t, "responses": responses},
		)
	}
}

var listTopics apiAction

func init() {
	listTopics = func(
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
		a.writeField(
			w,
			http.StatusOK,
			"topics",
			a.topics.List(id),
		)
	}
}

var reviews apiAction

func init() {
	reviews = func(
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
		a.writeField(
			w,
			http.StatusOK,
			"reviews",
			a.reviewSvc.Eligible(id, time.Now().UTC()),
		)
	}
}

var reopenTopic apiAction

func init() {
	reopenTopic = func(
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
		topicID := pathID(r.URL.Path, "/api/v1/topics/")
		topicID = topicID[:len(topicID)-len("/reopen")]
		t, err := a.reviewSvc.Reopen(id, topicID, time.Now().UTC())
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusCreated,
			"topic",
			t,
		)
	}
}
