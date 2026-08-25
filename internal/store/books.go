package store

import (
	"f/internal/domain"
	"strings"
)

func (s *Store) Book(familyID string,
	year int,
) (domain.AnnualBook, bool) {
	var out domain.AnnualBook
	ok := false
	_ = s.Read(func(st State) error {
		for _, v := range st.Books {
			if v.FamilyID == familyID && v.Year == year {
				out = v
				ok = true
				break
			}
		}
		return nil
	})
	return out, ok
}
func (s *Store) SaveBook(v domain.AnnualBook) error {
	return s.Write(func(st *State) error { st.Books[v.ID] = v; return nil })
}
func (s *Store) SaveEntry(v domain.BookEntry) error {
	return s.Write(func(st *State) error { st.Entries[v.ID] = v; return nil })
}
func (s *Store) Entries(bookID string) []domain.BookEntry {
	bookID = strings.TrimSpace(bookID)
	out := []domain.BookEntry{}
	_ = s.Read(func(st State) error {
		for _, v := range st.Entries {
			if v.BookID == bookID {
				out = append(out, v)
			}
		}
		return nil
	})
	return out
}
