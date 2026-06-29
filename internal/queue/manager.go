package queue

import (
	"fmt"

	"github.com/fajrulaulia/git-autopick/internal/storage"
)

type Status string

const (
	StatusWaiting    Status = "WAITING"
	StatusProcessing Status = "PROCESSING"
	StatusSuccess    Status = "SUCCESS"
	StatusFailed     Status = "FAILED"
)

type Item struct {
	Commit string `json:"commit"`
	Status Status `json:"status"`
}

type Queue struct {
	Pending []Item `json:"pending"`
}

type Manager struct {
	dir string
}

func NewManager(dir string) *Manager {
	return &Manager{dir: dir}
}

func (m *Manager) Push(commit string) error {
	q, err := m.loadOrCreate()
	if err != nil {
		return err
	}

	// don't enqueue if already exists
	for _, item := range q.Pending {
		if item.Commit == commit {
			return nil
		}
	}

	q.Pending = append(q.Pending, Item{Commit: commit, Status: StatusWaiting})
	return m.save(q)
}

func (m *Manager) Pop() (*Item, error) {
	q, err := m.loadOrCreate()
	if err != nil {
		return nil, err
	}

	if len(q.Pending) == 0 {
		return nil, nil
	}

	item := q.Pending[0]
	q.Pending = q.Pending[1:]
	if err := m.save(q); err != nil {
		return nil, err
	}

	return &item, nil
}

func (m *Manager) Peek() (*Item, error) {
	q, err := m.loadOrCreate()
	if err != nil {
		return nil, err
	}

	if len(q.Pending) == 0 {
		return nil, nil
	}

	item := q.Pending[0]
	return &item, nil
}

func (m *Manager) Empty() bool {
	q, err := m.loadOrCreate()
	if err != nil {
		return true
	}
	return len(q.Pending) == 0
}

func (m *Manager) Len() int {
	q, err := m.loadOrCreate()
	if err != nil {
		return 0
	}
	return len(q.Pending)
}

func (m *Manager) List() ([]Item, error) {
	q, err := m.loadOrCreate()
	if err != nil {
		return nil, err
	}
	return q.Pending, nil
}

func (m *Manager) Save() error {
	q, err := m.loadOrCreate()
	if err != nil {
		return err
	}
	return m.save(q)
}

func (m *Manager) Load() error {
	_, err := m.loadOrCreate()
	return err
}

func (m *Manager) Delete() error {
	return storage.Delete(m.dir, "queue.json")
}

func (m *Manager) Exists() bool {
	return storage.Exists(m.dir, "queue.json")
}

func (m *Manager) UpdateStatus(commit string, status Status) error {
	q, err := m.loadOrCreate()
	if err != nil {
		return err
	}

	for i, item := range q.Pending {
		if item.Commit == commit {
			q.Pending[i].Status = status
			return m.save(q)
		}
	}

	return fmt.Errorf("commit %s not found in queue", commit)
}

func (m *Manager) ResumePending() ([]Item, error) {
	q, err := m.loadOrCreate()
	if err != nil {
		return nil, err
	}

	var pending []Item
	for _, item := range q.Pending {
		if item.Status == StatusWaiting || item.Status == StatusProcessing {
			pending = append(pending, item)
		}
	}

	return pending, nil
}

func (m *Manager) loadOrCreate() (*Queue, error) {
	var q Queue
	if err := storage.Load(m.dir, "queue.json", &q); err != nil {
		// file doesn't exist yet, return empty queue
		return &Queue{Pending: []Item{}}, nil
	}
	if q.Pending == nil {
		q.Pending = []Item{}
	}
	return &q, nil
}

func (m *Manager) save(q *Queue) error {
	return storage.Save(m.dir, "queue.json", q)
}
