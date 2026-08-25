package service

import (
	"sort"
	"strings"
	"time"

	"f/internal/domain"
	"f/internal/store"
)

type CurationService struct {
	db       *store.Store
	families *FamilyService
}

func NewCurationService(db *store.Store, families *FamilyService) *CurationService {
	return &CurationService{db: db, families: families}
}

func (s *CurationService) Curate(familyID string,
	year int,
	now time.Time,
) (domain.BookCuration, error) {
	family, err := s.families.Get(familyID)
	if err != nil {
		return domain.BookCuration{}, err
	}
	members := s.families.Members(familyID)
	memberNames := make(map[string]string, len(members))
	for _, member := range members {
		memberNames[member.ID] = displayName(member)
	}
	months := make(map[int]*domain.MonthCuration)
	quotes := make(map[string][]domain.CurationQuote)
	themes := make(map[string]*domain.ThemeArcPoint)
	for _, topic := range s.db.Topics(familyID) {
		if topic.CreatedAt.Year() != year {
			continue
		}
		month := int(topic.CreatedAt.Month())
		monthly := months[month]
		if monthly == nil {
			monthly = &domain.MonthCuration{Month: month, Label: monthLabel(month), Highlights: []domain.CurationQuote{}}
			months[month] = monthly
		}
		monthly.TopicCount++
		arc := themes[topic.Theme]
		if arc == nil {
			arc = &domain.ThemeArcPoint{Theme: topic.Theme, FirstSeen: topic.CreatedAt, LastSeen: topic.CreatedAt, Direction: "出现"}
			themes[topic.Theme] = arc
		}
		if topic.CreatedAt.Before(arc.FirstSeen) {
			arc.FirstSeen = topic.CreatedAt
		}
		if topic.CreatedAt.After(arc.LastSeen) {
			arc.LastSeen = topic.CreatedAt
		}
		arc.Count++
		for _, response := range s.db.Responses(topic.ID) {
			if response.Status != domain.ResponseConfirmed || response.ConfirmedAt.Year() != year {
				continue
			}
			quote := curationQuote(topic, response, memberNames[response.MemberID])
			monthly.QuoteCount++
			monthly.Highlights = append(monthly.Highlights, quote)
			quotes[response.MemberID] = append(quotes[response.MemberID], quote)
		}
	}
	monthList := make([]domain.MonthCuration, 0, len(months))
	for _, month := range months {
		sort.SliceStable(month.Highlights, func(i, j int) bool { return quoteRank(month.Highlights[i]) > quoteRank(month.Highlights[j]) })
		if len(month.Highlights) > 3 {
			month.Highlights = month.Highlights[:3]
		}
		month.Mood = monthMood(month.QuoteCount, len(month.Highlights))
		monthList = append(monthList, *month)
	}
	sort.Slice(monthList, func(i, j int) bool { return monthList[i].Month < monthList[j].Month })
	memberSets := curateMembers(quotes, memberNames)
	arcList := make([]domain.ThemeArcPoint, 0, len(themes))
	for _, arc := range themes {
		arc.Direction, arc.Description = themeDirection(arc.Count, arc.FirstSeen, arc.LastSeen, year)
		arcList = append(arcList, *arc)
	}
	sort.Slice(arcList, func(i, j int) bool { return arcList[i].Count > arcList[j].Count })
	return domain.BookCuration{FamilyID: familyID, Year: year, Months: monthList, MemberQuotes: memberSets, ThemeArc: arcList, EditorialNote: editorialNote(family.Name, year, monthList, memberSets), GeneratedAt: now.UTC()}, nil
}

func (s *CurationService) Rhythm(familyID string,
	days int,
	now time.Time,
) (domain.ConversationRhythm, error) {
	if _, err := s.families.Get(familyID); err != nil {
		return domain.ConversationRhythm{}, err
	}
	if days < 7 {
		days = 7
	}
	if days > 180 {
		days = 180
	}
	start := dayStart(now).AddDate(0, 0, -(days - 1))
	stats := make(map[string]*domain.RhythmDay, days)
	for offset := 0; offset < days; offset++ {
		date := start.AddDate(0, 0, offset)
		key := date.Format("2006-01-02")
		stats[key] = &domain.RhythmDay{DateKey: key, Label: weekdayLabel(date.Weekday())}
	}
	for _, topic := range s.db.Topics(familyID) {
		key := topicDate(topic)
		day := stats[key]
		if day == nil {
			continue
		}
		day.TopicCount++
		for _, response := range s.db.Responses(topic.ID) {
			if response.Status != domain.ResponseConfirmed {
				continue
			}
			day.Answers++
			day.Members++
		}
	}
	daily := make([]domain.RhythmDay, 0, days)
	active := 0
	for offset := 0; offset < days; offset++ {
		key := start.AddDate(0, 0, offset).Format("2006-01-02")
		day := *stats[key]
		day.Intensity = rhythmIntensity(day)
		if day.TopicCount > 0 || day.Answers > 0 {
			active++
		}
		daily = append(daily, day)
	}
	best, quiet := rhythmExtremes(daily)
	return domain.ConversationRhythm{FamilyID: familyID, WindowDays: days, Daily: daily, BestDays: best, QuietDays: quiet, Consistency: float64(active) / float64(days), Recommendation: rhythmRecommendation(best, quiet, active, days), GeneratedAt: now.UTC()}, nil
}

func curationQuote(topic domain.Topic, response domain.Response, member string) domain.CurationQuote {
	text := strings.TrimSpace(response.Text)
	if text == "" {
		text = strings.TrimSpace(response.Transcript)
	}
	if len([]rune(text)) > 110 {
		text = string([]rune(text)[:110]) + "…"
	}
	reason := "留下了一个可以回看的具体片段"
	if len([]rune(text)) >= 40 {
		reason = "细节足够丰富，适合成为家庭记忆锚点"
	} else if response.AudioID != "" {
		reason = "保留了声音线索，适合回到当时的语气"
	}
	return domain.CurationQuote{TopicID: topic.ID, ResponseID: response.ID, MemberName: member, Theme: topic.Theme, Quote: text, Reason: reason}
}

func quoteRank(quote domain.CurationQuote) int {
	return len([]rune(quote.Quote)) + len([]rune(quote.Reason))*2
}

func curateMembers(quotes map[string][]domain.CurationQuote, names map[string]string) []domain.MemberQuoteSet {
	out := make([]domain.MemberQuoteSet, 0, len(quotes))
	for memberID, items := range quotes {
		sort.SliceStable(items, func(i, j int) bool { return quoteRank(items[i]) > quoteRank(items[j]) })
		if len(items) > 4 {
			items = items[:4]
		}
		signature := "用具体画面说话"
		if len(items) >= 3 {
			signature = "持续留下生活细节"
		} else if len(items) == 1 {
			signature = "开始留下自己的声音"
		}
		out = append(out, domain.MemberQuoteSet{MemberID: memberID, MemberName: names[memberID], Count: len(items), Quotes: items, Signature: signature})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

func themeDirection(count int,
	first,
	last time.Time,
	year int,
) (string, string) {
	if count >= 4 {
		return "回声", "这个主题多次回到餐桌，已经成为家庭共同语汇。"
	}
	if first.Year() == year && last.Year() == year && first.Month() != last.Month() {
		return "展开", "这个主题从一次提及延伸到了不同月份。"
	}
	return "出现", "这个主题留下了一个值得以后再问的入口。"
}

func monthMood(topicCount, highlights int) string {
	switch {
	case highlights >= 6:
		return "热络"
	case topicCount >= 3:
		return "有回声"
	case topicCount > 0:
		return "轻声"
	default:
		return "留白"
	}
}

func monthLabel(month int) string {
	return strings.TrimSpace(time.Date(2000, time.Month(month), 1, 0, 0, 0, 0, time.UTC).Format("January")) + "月"
}

func editorialNote(name string, year int, months []domain.MonthCuration, members []domain.MemberQuoteSet) string {
	if len(months) == 0 {
		return name + "在" + formatYear(year) + "还没有可编辑的确认回答，先从今天留下第一段。"
	}
	return name + "的" + formatYear(year) + "由" + formatInt(len(months)) + "个月份、" + formatInt(len(members)) + "个声音共同组成；回忆册保留的是反复出现的细节，而不只是发生过的日期。"
}

func rhythmIntensity(day domain.RhythmDay) float64 {
	return float64(day.TopicCount)*0.45 + float64(day.Answers)*0.4 + float64(day.Members)*0.15
}

func rhythmExtremes(days []domain.RhythmDay) ([]string, []string) {
	active := append([]domain.RhythmDay(nil), days...)
	sort.SliceStable(active, func(i, j int) bool { return active[i].Intensity > active[j].Intensity })
	best, quiet := []string{}, []string{}
	for _, day := range active {
		if day.Intensity > 0 && len(best) < 3 {
			best = append(best, day.DateKey)
		}
		if day.Intensity == 0 && len(quiet) < 3 {
			quiet = append(quiet, day.DateKey)
		}
	}
	return best, quiet
}

func rhythmRecommendation(best, quiet []string, active, days int) string {
	if len(best) > 0 && len(quiet) > 0 {
		return "把最活跃日的时间段留给需要完整讲述的话题，安静日则使用一句话入口，保持节律而不制造压力。"
	}
	if active == 0 {
		return "先选择一个固定的家庭时间，连续七天只记录一个具体画面。"
	}
	if active*2 < days {
		return "目前节奏偏稀疏，可以把下一次话题绑定到已经存在的家庭活动。"
	}
	return "当前节律稳定，继续保持短问题、多人补充和偶尔回看。"
}

func topicDate(topic domain.Topic) string {
	if topic.DateKey != "" {
		return topic.DateKey
	}
	return topic.CreatedAt.UTC().Format("2006-01-02")
}

func dayStart(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func weekdayLabel(day time.Weekday) string {
	labels := map[time.Weekday]string{time.Monday: "周一", time.Tuesday: "周二", time.Wednesday: "周三", time.Thursday: "周四", time.Friday: "周五", time.Saturday: "周六", time.Sunday: "周日"}
	return labels[day]
}

func formatYear(year int) string {
	return strings.TrimSpace(time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006")) + "年"
}
func formatInt(value int) string {
	return strings.TrimSpace(time.Date(2000, 1, value, 0, 0, 0, 0, time.UTC).Format("2"))
}
