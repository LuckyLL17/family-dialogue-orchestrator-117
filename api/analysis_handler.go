package api

import (
	"f/internal/domain"
	"net/http"
	"strconv"
	"time"
)

var readiness apiAction

func init() {
	readiness = func(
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
		report, err := a.readinessSvc.Build(familyID, time.Now().UTC())
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"readiness",
			report,
		)
	}
}

var participationMatrix apiAction

func init() {
	participationMatrix = func(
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
		matrix, err := a.participationSvc.Matrix(familyID, time.Now().UTC())
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"matrix",
			matrix,
		)
	}
}

var participationInvitations apiAction

func init() {
	participationInvitations = func(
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
		matrix, err := a.participationSvc.Matrix(familyID, time.Now().UTC())
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(w, http.StatusOK, map[string]any{
			"invitations":  matrix.InvitationPlan,
			"generated_at": matrix.GeneratedAt,
		})
	}
}

var bookCuration apiAction

func init() {
	bookCuration = func(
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
		year := time.Now().UTC().Year()
		if raw := r.URL.Query().Get("year"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 2000 || parsed > year+1 {
				a.fail(w, domain.ErrInvalid)
				return
			}
			year = parsed
		}
		curation, err := a.curationSvc.Curate(familyID, year, time.Now().UTC())
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"curation",
			curation,
		)
	}
}

var rhythm apiAction

func init() {
	rhythm = func(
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
		window := 30
		if raw := r.URL.Query().Get("days"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil {
				a.fail(w, err)
				return
			}
			window = parsed
		}
		if window < 7 || window > 180 {
			window = 30
		}
		result, err := a.curationSvc.Rhythm(familyID, window, time.Now().UTC())
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"rhythm",
			result,
		)
	}
}
