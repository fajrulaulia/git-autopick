package config

import "github.com/fajrulaulia/git-autopick/internal/storage"

type Config struct {
	Version  int    `json:"version"`
	Source   string `json:"source"`
	Mirror   string `json:"mirror"`
	AutoSync bool   `json:"autoSync"`
}

type Manager struct {
	dir string
}

func NewManager(dir string) *Manager {
	return &Manager{dir: dir}
}

func (m *Manager) Create(cfg Config) error {
	cfg.Version = 1
	return storage.Save(m.dir, "config.json", cfg)
}

func (m *Manager) Load() (*Config, error) {
	var cfg Config
	if err := storage.Load(m.dir, "config.json", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (m *Manager) Delete() error {
	return storage.Delete(m.dir, "config.json")
}

func (m *Manager) Exists() bool {
	return storage.Exists(m.dir, "config.json")
}

func (m *Manager) Validate() error {
	cfg, err := m.Load()
	if err != nil {
		return err
	}
	if cfg.Source == "" {
		return &ValidationError{"source branch is required"}
	}
	if cfg.Mirror == "" {
		return &ValidationError{"mirror branch is required"}
	}
	if cfg.Source == cfg.Mirror {
		return &ValidationError{"source and mirror must be different"}
	}
	return nil
}

type ValidationError struct {
	Msg string
}

func (e *ValidationError) Error() string {
	return "config validation: " + e.Msg
}
