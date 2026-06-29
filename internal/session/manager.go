package session

import (
	"time"

	"github.com/fajrulaulia/git-autopick/internal/storage"
)

type State string

const (
	StateRunning State = "RUNNING"
	StateWaiting State = "WAITING"
)

type Session struct {
	Source       string `json:"source"`
	Mirror       string `json:"mirror"`
	State        State  `json:"state"`
	LastMirrored string `json:"lastMirrored"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type Manager struct {
	dir string
}

func NewManager(dir string) *Manager {
	return &Manager{dir: dir}
}

func (m *Manager) Create(source, mirror string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	s := Session{
		Source:    source,
		Mirror:    mirror,
		State:     StateRunning,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return storage.Save(m.dir, "session.json", s)
}

func (m *Manager) Load() (*Session, error) {
	var s Session
	if err := storage.Load(m.dir, "session.json", &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (m *Manager) Save(s *Session) error {
	s.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return storage.Save(m.dir, "session.json", s)
}

func (m *Manager) Delete() error {
	return storage.Delete(m.dir, "session.json")
}

func (m *Manager) UpdateLastMirrored(hash string) error {
	s, err := m.Load()
	if err != nil {
		return err
	}
	s.LastMirrored = hash
	return m.Save(s)
}

func (m *Manager) Exists() bool {
	return storage.Exists(m.dir, "session.json")
}
