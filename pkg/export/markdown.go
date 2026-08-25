package export

import (
	"f/internal/domain"
	"fmt"
	"strings"
)

func BuildMarkdown(book domain.AnnualBook, entries []domain.BookEntry, topics map[string]domain.Topic, responses map[string]domain.Response, members map[string]domain.Member) string {
	var b strings.Builder
	b.WriteString("# " + book.Title + "\n\n")
	b.WriteString(book.Introduction + "\n\n")
	b.WriteString("## 家庭关键词\n\n")
	b.WriteString(strings.Join(book.Keywords, " · ") + "\n\n")
	for _, e := range entries {
		t := topics[e.TopicID]
		r := responses[e.ResponseID]
		m := members[r.MemberID]
		b.WriteString(fmt.Sprintf("## %d月｜%s\n\n**话题**：%s\n\n**%s的回答**：%s\n\n", e.Month, t.Title, t.Title, m.CallName, choose(e.Quote, r.Text)))
	}
	return b.String()
}
func choose(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
