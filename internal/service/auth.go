package service

import (
	"f/internal/domain"
	"f/internal/store"
	"f/pkg/id"
	"f/pkg/password"
	"strings"
	"time"
)

type Auth struct {
	db  *store.Store
	ttl time.Duration
}

func NewAuth(db *store.Store, ttl time.Duration) *Auth { return &Auth{db: db, ttl: ttl} }
func (a *Auth) Register(email,
	name,
	raw string,
) (store.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || name == "" || len(raw) < 6 {
		return store.User{}, domain.ErrInvalid
	}
	if _, ok := a.db.UserByEmail(email); ok {
		return store.User{}, domain.ErrConflict
	}
	u := store.User{ID: id.New("usr"), Email: email, Name: name, PasswordDigest: password.Digest(raw), CreatedAt: time.Now().UTC().Format(time.RFC3339)}
	return u, a.db.SaveUser(u)
}
func (a *Auth) Login(email,
	raw string,
) (domain.Session, store.User, error) {
	u, ok := a.db.UserByEmail(strings.ToLower(strings.TrimSpace(email)))
	if !ok || !password.Matches(u.PasswordDigest, raw) {
		return domain.Session{}, store.User{}, domain.ErrForbidden
	}
	s := domain.Session{Token: id.New("sess"), UserID: u.ID, ExpiresAt: time.Now().UTC().Add(a.ttl)}
	return s, u, a.db.SaveSession(s)
}
func (a *Auth) Session(token string) (domain.Session, store.User, error) {
	s, ok := a.db.Session(token)
	if !ok || s.ExpiresAt.Before(time.Now().UTC()) {
		return domain.Session{}, store.User{}, domain.ErrForbidden
	}
	u, ok := a.db.User(s.UserID)
	if !ok {
		return domain.Session{}, store.User{}, domain.ErrForbidden
	}
	return s, u, nil
}
