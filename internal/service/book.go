package service

import (
	"f/internal/domain"
	"f/internal/store"
	"f/pkg/export"
	"f/pkg/id"
	"fmt"
	"sort"
	"strings"
	"time"
)

type BookService struct {
	db       *store.Store
	families *FamilyService
}

func NewBookService(db *store.Store, f *FamilyService) *BookService {
	return &BookService{db: db, families: f}
}
func (s *BookService) Generate(familyID string,
	year int,
) (domain.AnnualBook, error) {
	family, err := s.families.Get(familyID)
	if err != nil {
		return domain.AnnualBook{}, err
	}
	if existing, ok := s.db.Book(familyID, year); ok && existing.Status == "ready" {
		return existing, nil
	}
	topics := s.db.Topics(familyID)
	members := s.families.Members(familyID)
	memberMap := map[string]domain.Member{}
	for _, m := range members {
		memberMap[m.ID] = m
	}
	keywords := map[string]int{}
	entries := []domain.BookEntry{}
	for _, t := range topics {
		for _, r := range s.db.Responses(t.ID) {
			if r.Status == domain.ResponseDraft {
				continue
			}
			if r.Text == "" {
				continue
			}
			month := int(r.ConfirmedAt.Month())
			quote := r.Text
			if len(quote) > 80 {
				quote = quote[:80] + "…"
			}
			entry := domain.BookEntry{ID: id.New("entry"), TopicID: t.ID, ResponseID: r.ID, Month: month, Quote: quote, Highlight: len(r.Text) > 20, CreatedAt: time.Now().UTC()}
			entries = append(entries, entry)
			keywords[t.Theme]++
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Month < entries[j].Month })
	kw := make([]string, 0, len(keywords))
	for k := range keywords {
		kw = append(kw, k)
	}
	sort.Strings(kw)
	book := domain.AnnualBook{ID: id.New("book"), FamilyID: familyID, Year: year, Status: "ready", Title: fmt.Sprintf("%s %d 年度对话录", family.Name, year), Introduction: "这一年，我们没有只记录大事，也保存了餐桌上那些慢慢说出来的心里话。", Keywords: kw, GeneratedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	tm := map[string]domain.Topic{}
	rm := map[string]domain.Response{}
	for _, t := range topics {
		tm[t.ID] = t
		for _, r := range s.db.Responses(t.ID) {
			rm[r.ID] = r
		}
	}
	book.Markdown = export.BuildMarkdown(book, entries, tm, rm, memberMap)
	if err := s.db.SaveBook(book); err != nil {
		return book, err
	}
	for _, entry := range entries {
		entry.BookID = book.ID
		if err := s.db.SaveEntry(entry); err != nil {
			return book, err
		}
	}
	return book, nil
}
func (s *BookService) Get(familyID string,
	year int,
) (domain.AnnualBook, error) {
	b, ok := s.db.Book(familyID, year)
	if !ok {
		return b, domain.ErrNotFound
	}
	return b, nil
}
func (s *BookService) ExportPDF(familyID string,
	year int,
) ([]byte, error) {
	b, err := s.Get(familyID, year)
	if err != nil {
		return nil, err
	}
	return export.BuildPDF(strings.ReplaceAll(b.Markdown, "#", "")), nil
}
