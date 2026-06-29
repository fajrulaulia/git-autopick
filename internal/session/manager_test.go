package session_test

import (
	"testing"

	"github.com/fajrulaulia/git-autopick/internal/session"
)

func TestCreateSession(t *testing.T) {
	dir := t.TempDir()
	m := session.NewManager(dir)

	if err := m.Create("dev", "staging"); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if !m.Exists() {
		t.Fatal("session should exist")
	}
}

func TestLoadSession(t *testing.T) {
	dir := t.TempDir()
	m := session.NewManager(dir)

	m.Create("dev", "staging")

	s, err := m.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if s.Source != "dev" || s.Mirror != "staging" {
		t.Fatalf("got %+v", s)
	}

	if s.State != session.StateRunning {
		t.Fatalf("expected state RUNNING, got %s", s.State)
	}

	if s.CreatedAt == "" || s.UpdatedAt == "" {
		t.Fatal("timestamps should be set")
	}
}

func TestSaveSession(t *testing.T) {
	dir := t.TempDir()
	m := session.NewManager(dir)

	m.Create("dev", "staging")
	s, _ := m.Load()
	s.State = session.StateWaiting

	if err := m.Save(s); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, _ := m.Load()
	if loaded.State != session.StateWaiting {
		t.Fatalf("expected WAITING, got %s", loaded.State)
	}
}

func TestDeleteSession(t *testing.T) {
	dir := t.TempDir()
	m := session.NewManager(dir)

	m.Create("dev", "staging")
	if err := m.Delete(); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if m.Exists() {
		t.Fatal("session should be deleted")
	}
}

func TestUpdateLastMirrored(t *testing.T) {
	dir := t.TempDir()
	m := session.NewManager(dir)

	m.Create("dev", "staging")

	if err := m.UpdateLastMirrored("abc123"); err != nil {
		t.Fatalf("UpdateLastMirrored failed: %v", err)
	}

	s, _ := m.Load()
	if s.LastMirrored != "abc123" {
		t.Fatalf("expected abc123, got %s", s.LastMirrored)
	}
}
