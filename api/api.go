package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"f/internal/domain"
	"f/internal/middleware"
	"f/internal/service"
	"f/internal/store"
	"f/pkg/errors"
	"f/pkg/jsonx"
	"f/pkg/metrics"
)

type apiAction func(*API, http.ResponseWriter, *http.Request)

type API struct {
	db               *store.Store
	auth             *service.Auth
	families         *service.FamilyService
	topics           *service.TopicService
	reviewSvc        *service.ReviewService
	answers          *service.ResponseService
	audio            *service.AudioService
	books            *service.BookService
	statsSvc         *service.StatsService
	tasks            *service.TaskService
	metrics          *metrics.Registry
	guides           *service.GuideService
	safety           *service.SafetyService
	pulseSvc         *service.PulseService
	plans            *service.PlanService
	eventsSvc        *service.EventService
	insightsSvc      *service.InsightService
	compareSvc       *service.CompareService
	readinessSvc     *service.ReadinessService
	participationSvc *service.ParticipationService
	curationSvc      *service.CurationService
}

func New(db *store.Store, auth *service.Auth, families *service.FamilyService, topics *service.TopicService, reviewSvc *service.ReviewService, answers *service.ResponseService, audio *service.AudioService, books *service.BookService, statsSvc *service.StatsService, tasks *service.TaskService, guides *service.GuideService, safety *service.SafetyService, pulseSvc *service.PulseService, plans *service.PlanService, eventsSvc *service.EventService, insightsSvc *service.InsightService, compareSvc *service.CompareService, readinessSvc *service.ReadinessService, participationSvc *service.ParticipationService, curationSvc *service.CurationService, reg *metrics.Registry) *API {
	return &API{db: db, auth: auth, families: families, topics: topics, reviewSvc: reviewSvc, answers: answers, audio: audio, books: books, statsSvc: statsSvc, tasks: tasks, guides: guides, safety: safety, pulseSvc: pulseSvc, plans: plans, eventsSvc: eventsSvc, insightsSvc: insightsSvc, compareSvc: compareSvc, readinessSvc: readinessSvc, participationSvc: participationSvc, curationSvc: curationSvc, metrics: reg}
}

func (a *API) write(w http.ResponseWriter,
	status int,
	value any,
) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = jsonx.Encode(w, value)
}
func (a *API) writeField(w http.ResponseWriter, status int, key string, value any) {
	a.write(w, status, map[string]any{key: value})
}
func (a *API) fail(w http.ResponseWriter,
	err error,
) {
	status, body := errors.Normalize(err)
	a.write(w, status, body)
}
func decode(r *http.Request, target any) error {
	if r.Body == nil {
		return domain.ErrInvalid
	}
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(target)
}
func pathID(path, prefix string) string              { return strings.Trim(strings.TrimPrefix(path, prefix), "/") }
func session(r *http.Request) (domain.Session, bool) { return middleware.SessionFrom(r) }
func (a *API) familyID(r *http.Request) (string, bool) {
	s, ok := session(r)
	return s.FamilyID, ok && s.FamilyID != ""
}
func (a *API) requireFamily(w http.ResponseWriter,
	r *http.Request,
) (string, bool) {
	id, ok := a.familyID(r)
	if !ok {
		a.writeField(
			w,
			http.StatusUnauthorized,
			"error",
			"请先登录并选择家庭",
		)
	}
	return id, ok
}
