package config_test

import (
	"testing"

	"github.com/fajrulaulia/git-autopick/internal/config"
)

func TestCreateAndLoad(t *testing.T) {
	dir := t.TempDir()
	m := config.NewManager(dir)

	cfg := config.Config{Source: "dev", Mirror: "staging"}
	if err := m.Create(cfg); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if !m.Exists() {
		t.Fatal("config should exist")
	}

	loaded, err := m.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Source != "dev" || loaded.Mirror != "staging" {
		t.Fatalf("got %+v", loaded)
	}

	if loaded.Version != 1 {
		t.Fatalf("version should be 1, got %d", loaded.Version)
	}
}

func TestValidate(t *testing.T) {
	dir := t.TempDir()
	m := config.NewManager(dir)

	if err := m.Validate(); err == nil {
		t.Fatal("expected validation error for non-existent config")
	}

	m.Create(config.Config{Source: "dev", Mirror: "staging"})
	if err := m.Validate(); err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
}

func TestValidateSameBranch(t *testing.T) {
	dir := t.TempDir()
	m := config.NewManager(dir)

	m.Create(config.Config{Source: "dev", Mirror: "dev"})
	if err := m.Validate(); err == nil {
		t.Fatal("expected error for same source and mirror")
	}
}

func TestDelete(t *testing.T) {
	dir := t.TempDir()
	m := config.NewManager(dir)

	m.Create(config.Config{Source: "dev", Mirror: "staging"})
	if err := m.Delete(); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if m.Exists() {
		t.Fatal("config should be deleted")
	}
}
