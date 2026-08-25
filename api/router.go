package api

import (
	"f/internal/middleware"
	"f/internal/service"
	"f/pkg/metrics"
	"net/http"
	"strings"
)

func Router(a *API, auth *service.Auth, limit int, frontend http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		a.write(w, http.StatusOK, map[string]any{"status": "ok", "service": "family-dialogue-orchestrator", "metrics": a.metrics.Snapshot()})
	})
	mux.Handle("/api/v1/auth/register", method(http.MethodPost, func(w http.ResponseWriter, r *http.Request) { register(a, w, r) }))
	mux.Handle("/api/v1/auth/login", method(http.MethodPost, func(w http.ResponseWriter, r *http.Request) { login(a, w, r) }))
	mux.Handle("/api/v1/session", middleware.RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { sessionInfo(a, w, r) })))
	protected := middleware.RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { dispatch(a, w, r) }))
	mux.Handle("/api/v1/", protected)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/healthz" {
			frontend.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
	return middleware.CORS(middleware.Logging(a.metrics, middleware.RateLimit(middleware.NewLimiter(limit), mux)))
}
func method(want string, handler http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != want {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		handler(w, r)
	})
}

var dispatch apiAction

func init() {
	dispatch = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		p := r.URL.Path
		switch {
		case p == "/api/v1/session":
			sessionInfo(a, w, r)
		case p == "/api/v1/family" && r.Method == http.MethodPost:
			createFamily(a, w, r)
		case p == "/api/v1/family" && r.Method == http.MethodGet:
			getFamily(a, w, r)
		case p == "/api/v1/family" && r.Method == http.MethodPut:
			updateFamily(a, w, r)
		case p == "/api/v1/family/members" && r.Method == http.MethodGet:
			listMembers(a, w, r)
		case p == "/api/v1/family/members" && r.Method == http.MethodPost:
			addMember(a, w, r)
		case strings.HasPrefix(p, "/api/v1/family/members/") && r.Method == http.MethodPut:
			updateMember(a, w, r)
		case strings.HasPrefix(p, "/api/v1/family/members/") && r.Method == http.MethodDelete:
			deleteMember(a, w, r)
		case p == "/api/v1/family/preferences" && r.Method == http.MethodGet:
			getPreference(a, w, r)
		case p == "/api/v1/family/preferences" && r.Method == http.MethodPut:
			updatePreference(a, w, r)
		case p == "/api/v1/family/dynamics" && r.Method == http.MethodGet:
			listDynamics(a, w, r)
		case p == "/api/v1/family/dynamics" && r.Method == http.MethodPost:
			addDynamic(a, w, r)
		case p == "/api/v1/family/relationships" && r.Method == http.MethodPost:
			addRelationship(a, w, r)
		case p == "/api/v1/topics/generate" && r.Method == http.MethodPost:
			generateTopic(a, w, r)
		case p == "/api/v1/topics/today" && r.Method == http.MethodGet:
			todayTopic(a, w, r)
		case p == "/api/v1/topics/safety" && r.Method == http.MethodPost:
			safetyCheck(a, w, r)
		case strings.HasSuffix(p, "/guide") && strings.HasPrefix(p, "/api/v1/topics/") && r.Method == http.MethodGet:
			topicGuide(a, w, r)
		case p == "/api/v1/topics" && r.Method == http.MethodGet:
			listTopics(a, w, r)
		case p == "/api/v1/compare" && r.Method == http.MethodGet:
			compareTheme(a, w, r)
		case strings.HasSuffix(p, "/compare") && strings.HasPrefix(p, "/api/v1/topics/") && r.Method == http.MethodGet:
			compareTopic(a, w, r)
		case p == "/api/v1/topics/review" && r.Method == http.MethodGet:
			reviews(a, w, r)
		case strings.HasSuffix(p, "/reopen") && strings.HasPrefix(p, "/api/v1/topics/") && r.Method == http.MethodPost:
			reopenTopic(a, w, r)
		case strings.HasSuffix(p, "/responses") && strings.HasPrefix(p, "/api/v1/topics/") && r.Method == http.MethodGet:
			listResponses(a, w, r)
		case strings.HasSuffix(p, "/responses") && strings.HasPrefix(p, "/api/v1/topics/") && r.Method == http.MethodPost:
			submitResponse(a, w, r)
		case strings.HasSuffix(p, "/audio") && strings.HasPrefix(p, "/api/v1/topics/") && r.Method == http.MethodPost:
			uploadAudio(a, w, r)
		case strings.HasPrefix(p, "/api/v1/responses/") && r.Method == http.MethodDelete:
			withdrawResponse(a, w, r)
		case p == "/api/v1/annual-book" && r.Method == http.MethodGet:
			getBook(a, w, r)
		case p == "/api/v1/annual-book/generate" && r.Method == http.MethodPost:
			generateBook(a, w, r)
		case p == "/api/v1/annual-book/export" && r.Method == http.MethodGet:
			exportBook(a, w, r)
		case p == "/api/v1/stats" && r.Method == http.MethodGet:
			stats(a, w, r)
		case p == "/api/v1/pulse" && r.Method == http.MethodGet:
			pulse(a, w, r)
		case p == "/api/v1/plan" && r.Method == http.MethodGet:
			getPlan(a, w, r)
		case p == "/api/v1/plan/generate" && r.Method == http.MethodPost:
			generatePlan(a, w, r)
		case p == "/api/v1/insights" && r.Method == http.MethodGet:
			insights(a, w, r)
		case p == "/api/v1/insights/refresh" && r.Method == http.MethodPost:
			refreshInsight(a, w, r)
		case p == "/api/v1/events" && r.Method == http.MethodGet:
			events(a, w, r)
		case p == "/api/v1/readiness" && r.Method == http.MethodGet:
			readiness(a, w, r)
		case p == "/api/v1/participation/matrix" && r.Method == http.MethodGet:
			participationMatrix(a, w, r)
		case p == "/api/v1/participation/invitations" && r.Method == http.MethodGet:
			participationInvitations(a, w, r)
		case p == "/api/v1/annual-book/curation" && r.Method == http.MethodGet:
			bookCuration(a, w, r)
		case p == "/api/v1/rhythm" && r.Method == http.MethodGet:
			rhythm(a, w, r)
		case strings.HasPrefix(p, "/api/v1/tasks/") && r.Method == http.MethodGet:
			task(a, w, r)
		default:
			http.NotFound(w, r)
		}
	}
}

var _ = metrics.Registry{}
