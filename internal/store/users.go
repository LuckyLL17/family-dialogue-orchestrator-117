package store

import (
	"f/internal/domain"
	"strings"
)

func (s *Store) UserByEmail(email string) (User, bool) {
	var out User
	ok := false
	_ = s.Read(func(st State) error {
		for _, u := range st.Users {
			if u.Email == email {
				out = u
				ok = true
				break
			}
		}
		return nil
	})
	return out, ok
}
func (s *Store) User(id string) (User, bool) {
	return readOne(s, func(st State) (User, bool) { value, ok := st.Users[id]; return value, ok })
}
func (s *Store) SaveUser(u User) error {
	u.Email = strings.TrimSpace(u.Email)
	return s.Write(func(st *State) error {
		st.Users[u.ID] = u
		return nil
	})
}
func (s *Store) SaveSession(session domain.Session) error {
	return s.Write(func(st *State) error { st.Sessions[session.Token] = session; return nil })
}
func (s *Store) Session(token string) (domain.Session, bool) {
	return readOne(s, func(st State) (domain.Session, bool) { value, ok := st.Sessions[token]; return value, ok })
}
