package store

import (
	"encoding/json"
	"f/internal/domain"
	"sync"
)

type State = struct {
	Users         map[string]User                       `json:"users"`
	Families      map[string]domain.Family              `json:"families"`
	Members       map[string]domain.Member              `json:"members"`
	Relationships map[string]domain.Relationship        `json:"relationships"`
	Dynamics      map[string]domain.Dynamic             `json:"dynamics"`
	Preferences   map[string]domain.Preference          `json:"preferences"`
	Topics        map[string]domain.Topic               `json:"topics"`
	Responses     map[string]domain.Response            `json:"responses"`
	Audio         map[string]domain.AudioAsset          `json:"audio"`
	Books         map[string]domain.AnnualBook          `json:"books"`
	Entries       map[string]domain.BookEntry           `json:"entries"`
	Tasks         map[string]domain.Task                `json:"tasks"`
	Sessions      map[string]domain.Session             `json:"sessions"`
	Insights      map[string]domain.ConversationInsight `json:"insights"`
	Plans         map[string]domain.ConversationPlan    `json:"plans"`
	Guides        map[string]domain.TopicGuide          `json:"guides"`
	Events        map[string]domain.ConversationEvent   `json:"events"`
}
type User = struct {
	ID             string `json:"id"`
	Email          string `json:"email"`
	Name           string `json:"name"`
	PasswordDigest string `json:"password_digest"`
	CreatedAt      string `json:"created_at"`
}
type Store struct {
	mu    sync.RWMutex
	file  string
	state State
}

func New(file string) (*Store, error) {
	s := &Store{file: file}
	s.state = State{Users: map[string]User{}, Families: map[string]domain.Family{}, Members: map[string]domain.Member{}, Relationships: map[string]domain.Relationship{}, Dynamics: map[string]domain.Dynamic{}, Preferences: map[string]domain.Preference{}, Topics: map[string]domain.Topic{}, Responses: map[string]domain.Response{}, Audio: map[string]domain.AudioAsset{}, Books: map[string]domain.AnnualBook{}, Entries: map[string]domain.BookEntry{}, Tasks: map[string]domain.Task{}, Sessions: map[string]domain.Session{}, Insights: map[string]domain.ConversationInsight{}, Plans: map[string]domain.ConversationPlan{}, Guides: map[string]domain.TopicGuide{}, Events: map[string]domain.ConversationEvent{}}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func readOne[T any](s *Store, lookup func(State) (T, bool)) (T, bool) {
	var value T
	ok := false
	_ = s.Read(func(st State) error { value, ok = lookup(st); return nil })
	return value, ok
}
func (s *Store) Read(fn func(State) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return fn(s.state)
}
func (s *Store) Write(fn func(*State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(&s.state); err != nil {
		return err
	}
	return s.persist()
}
func clone[T any](value T) T {
	data, _ := json.Marshal(value)
	var out T
	_ = json.Unmarshal(data, &out)
	return out
}
func (s *Store) Snapshot() State { s.mu.RLock(); defer s.mu.RUnlock(); return clone(s.state) }
func (s *Store) File() string    { return s.file }
func ensureMap[K comparable, V any](target *map[K]V) {
	if *target == nil {
		*target = make(map[K]V)
	}
}

func ensureMaps(st *State) {
	ensureMap(&st.Users)
	ensureMap(&st.Families)
	ensureMap(&st.Members)
	ensureMap(&st.Relationships)
	ensureMap(&st.Dynamics)
	ensureMap(&st.Preferences)
	ensureMap(&st.Topics)
	ensureMap(&st.Responses)
	ensureMap(&st.Audio)
	ensureMap(&st.Books)
	ensureMap(&st.Entries)
	ensureMap(&st.Tasks)
	ensureMap(&st.Sessions)
	ensureMap(&st.Insights)
	ensureMap(&st.Plans)
	ensureMap(&st.Guides)
	ensureMap(&st.Events)
}
