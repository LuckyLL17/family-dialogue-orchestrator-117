package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"f/internal/domain"
)

type familyRequest = struct {
	Name  string `json:"name"`
	Motto string `json:"motto"`
}
type memberRequest = struct {
	Name       string   `json:"name"`
	CallName   string   `json:"call_name"`
	Age        int      `json:"age"`
	Occupation string   `json:"occupation"`
	Role       string   `json:"role"`
	Generation int      `json:"generation"`
	Traits     []string `json:"traits"`
}
type preferenceRequest = struct {
	Tone            string   `json:"tone"`
	MaxSensitivity  int      `json:"max_sensitivity"`
	CooldownDays    int      `json:"cooldown_days"`
	DailyEnabled    bool     `json:"daily_enabled"`
	SafeTopics      []string `json:"safe_topics"`
	ForbiddenTopics []string `json:"forbidden_topics"`
}
type dynamicRequest = struct {
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	OccurredOn string `json:"occurred_on"`
}
type relationshipRequest = struct {
	FromMemberID string `json:"from_member_id"`
	ToMemberID   string `json:"to_member_id"`
	Kind         string `json:"kind"`
}

var createFamily apiAction

func init() {
	createFamily = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		s, _ := session(r)
		var req familyRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		f, err := a.families.Create(s.UserID, req.Name, req.Motto)
		if err != nil {
			a.fail(w, err)
			return
		}
		tok := s
		tok.FamilyID = f.ID
		_ = a.db.SaveSession(tok)
		_, _ = a.eventsSvc.Append(f.ID, s.UserID, "family.created", "family", f.ID, map[string]string{"name": f.Name})
		a.write(w, http.StatusCreated, map[string]any{"family": f, "session": tok})
	}
}

var getFamily apiAction

func init() {
	getFamily = func(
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
		f, err := a.families.Get(id)
		if err != nil {
			a.fail(w, err)
			return
		}
		members := a.families.Members(id)
		relationships := a.families.Relationships(id)
		dynamics := a.families.Dynamics(id)
		preference := a.families.Preference(id)
		a.write(w, http.StatusOK, map[string]any{"family": f, "members": members, "relationships": relationships, "dynamics": dynamics, "preference": preference})
	}
}

var updateFamily apiAction

func init() {
	updateFamily = func(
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
		var req familyRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		f, err := a.families.Update(id, req.Name, req.Motto)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"family",
			f,
		)
	}
}

var listMembers apiAction

func init() {
	listMembers = func(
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
			"members",
			a.families.Members(id),
		)
	}
}

var addMember apiAction

func init() {
	addMember = func(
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
		var req memberRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		m, err := a.families.AddMember(id, req.Name, req.CallName, req.Role, req.Occupation, req.Age, req.Generation, req.Traits)
		if err != nil {
			a.fail(w, err)
			return
		}
		_, _ = a.eventsSvc.Append(id, "", "member.added", "member", m.ID, map[string]string{"call_name": m.CallName})
		a.writeField(
			w,
			http.StatusCreated,
			"member",
			m,
		)
	}
}

var updateMember apiAction

func init() {
	updateMember = func(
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
		memberID := pathID(r.URL.Path, "/api/v1/family/members/")
		var req memberRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		m := domain.Member{ID: memberID, FamilyID: id, Name: req.Name, CallName: req.CallName, Age: req.Age, Occupation: req.Occupation, Role: req.Role, Generation: req.Generation, Traits: req.Traits}
		out, err := a.families.UpdateMember(m)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"member",
			out,
		)
	}
}

var deleteMember apiAction

func init() {
	deleteMember = func(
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
		memberID := pathID(r.URL.Path, "/api/v1/family/members/")
		if err := a.families.RemoveMember(id, memberID); err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"deleted",
			true,
		)
	}
}

var getPreference apiAction

func init() {
	getPreference = func(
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
			"preference",
			a.families.Preference(id),
		)
	}
}

var updatePreference apiAction

func init() {
	updatePreference = func(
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
		var req preferenceRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		pref := domain.Preference{FamilyID: id, Tone: req.Tone, MaxSensitivity: domain.Sensitivity(req.MaxSensitivity), CooldownDays: req.CooldownDays, DailyEnabled: req.DailyEnabled, SafeTopics: req.SafeTopics, ForbiddenTopics: req.ForbiddenTopics}
		out, err := a.families.SavePreference(pref)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"preference",
			out,
		)
	}
}

var addDynamic apiAction

func init() {
	addDynamic = func(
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
		var req dynamicRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		date := time.Now().UTC()
		if req.OccurredOn != "" {
			if parsed, e := time.Parse("2006-01-02", strings.TrimSpace(req.OccurredOn)); e == nil {
				date = parsed
			}
		}
		d, err := a.families.AddDynamic(id, req.Title, req.Detail, date)
		if err != nil {
			a.fail(w, err)
			return
		}
		_, _ = a.eventsSvc.Append(id, "", "dynamic.added", "dynamic", d.ID, map[string]string{"title": d.Title})
		a.writeField(
			w,
			http.StatusCreated,
			"dynamic",
			d,
		)
	}
}

var listDynamics apiAction

func init() {
	listDynamics = func(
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
			"dynamics",
			a.families.Dynamics(id),
		)
	}
}

var addRelationship apiAction

func init() {
	addRelationship = func(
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
		var req relationshipRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		rel, err := a.families.AddRelationship(id, req.FromMemberID, req.ToMemberID, req.Kind)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusCreated,
			"relationship",
			rel,
		)
	}
}

func parseInt(value string, fallback int) int {
	n, e := strconv.Atoi(value)
	if e != nil {
		return fallback
	}
	return n
}
