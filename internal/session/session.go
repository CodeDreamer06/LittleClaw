package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"littleclaw/internal/provider"
)

type Event struct {
	Kind      string    `json:"kind"`
	Label     string    `json:"label"`
	Body      string    `json:"body,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

type Summary struct {
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Session struct {
	ID         string             `json:"id"`
	Title      string             `json:"title"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
	CWD        string             `json:"cwd"`
	Provider   string             `json:"provider"`
	Model      string             `json:"model"`
	Messages   []provider.Message `json:"messages"`
	Events     []Event            `json:"events"`
	Summaries  []Summary          `json:"summaries"`
	Compacted  bool               `json:"compacted"`
	TokenUsage provider.Usage     `json:"token_usage"`
}

type Store struct {
	root string
}

type SummaryBuilder func([]provider.Message) string

func NewStore(root string) (*Store, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

func New(cwd, providerName, model string) Session {
	now := time.Now()
	return Session{
		ID:        now.Format("20060102-150405") + "-" + strconv.FormatInt(now.UnixMilli()%1000, 10),
		Title:     "New mission",
		CreatedAt: now,
		UpdatedAt: now,
		CWD:       cwd,
		Provider:  providerName,
		Model:     model,
	}
}

func (s *Store) Save(sess Session) error {
	sess.UpdatedAt = time.Now()
	data, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(sess.ID), data, 0o644)
}

func (s *Store) Load(id string) (Session, error) {
	data, err := os.ReadFile(s.path(id))
	if err != nil {
		return Session{}, err
	}
	var sess Session
	if err := json.Unmarshal(data, &sess); err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *Store) List() ([]Session, error) {
	items, err := os.ReadDir(s.root)
	if err != nil {
		return nil, err
	}
	out := make([]Session, 0, len(items))
	for _, item := range items {
		if item.IsDir() || !strings.HasSuffix(item.Name(), ".json") {
			continue
		}
		sess, err := s.Load(strings.TrimSuffix(item.Name(), ".json"))
		if err == nil {
			out = append(out, sess)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out, nil
}

func (s *Store) Compact(sess *Session, build SummaryBuilder) error {
	if len(sess.Messages) < 4 {
		return nil
	}
	summary := Summary{
		Content:   build(sess.Messages[:len(sess.Messages)-2]),
		CreatedAt: time.Now(),
	}
	sess.Summaries = append(sess.Summaries, summary)
	sess.Messages = append([]provider.Message{{
		Role:    provider.RoleSystem,
		Content: "Conversation summary:\n" + summary.Content,
	}}, sess.Messages[len(sess.Messages)-2:]...)
	sess.Compacted = true
	sess.Events = append(sess.Events, Event{
		Kind:      "compact",
		Label:     "Conversation compacted",
		Body:      summary.Content,
		Timestamp: time.Now(),
	})
	return s.Save(*sess)
}

func (s *Store) path(id string) string {
	return filepath.Join(s.root, fmt.Sprintf("%s.json", id))
}
