package api

import (
	"net/http"
	"time"
)

type registerRequest = struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}
type loginRequest = struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

var register apiAction

func init() {
	register = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		var req registerRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		u, err := a.auth.Register(req.Email, req.Name, req.Password)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusCreated,
			"user",
			u,
		)
	}
}

var login apiAction

func init() {
	login = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		var req loginRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		s, u, err := a.auth.Login(req.Email, req.Password)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(w, http.StatusOK, map[string]any{"token": s.Token, "expires_at": s.ExpiresAt, "user": u})
	}
}

var sessionInfo apiAction

func init() {
	sessionInfo = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		s, ok := session(r)
		if !ok {
			a.writeField(
				w,
				http.StatusUnauthorized,
				"error",
				"需要登录",
			)
			return
		}
		_, u, err := a.auth.Session(s.Token)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(w, http.StatusOK, map[string]any{"session": s, "user": u, "server_time": time.Now().UTC()})
	}
}
