package storage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fajrulaulia/git-autopick/internal/storage"
)

type testData struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()

	data := testData{Name: "test", Value: 42}
	if err := storage.Save(dir, "test.json", data); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	var loaded testData
	if err := storage.Load(dir, "test.json", &loaded); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Name != "test" || loaded.Value != 42 {
		t.Fatalf("got %+v, want %+v", loaded, data)
	}
}

func TestExists(t *testing.T) {
	dir := t.TempDir()

	if storage.Exists(dir, "test.json") {
		t.Fatal("should not exist yet")
	}

	storage.Save(dir, "test.json", testData{Name: "x"})

	if !storage.Exists(dir, "test.json") {
		t.Fatal("should exist now")
	}
}

func TestDelete(t *testing.T) {
	dir := t.TempDir()

	storage.Save(dir, "test.json", testData{Name: "x"})
	if err := storage.Delete(dir, "test.json"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if storage.Exists(dir, "test.json") {
		t.Fatal("should be deleted")
	}
}

func TestDir(t *testing.T) {
	repoPath := "/repo"
	d := storage.Dir(repoPath)
	expected := filepath.Join("/repo", ".git", "autopick")
	if d != expected {
		t.Fatalf("got %s, want %s", d, expected)
	}
}

func TestDirWithTemp(t *testing.T) {
	dir := t.TempDir()
	repoPath := filepath.Join(dir, ".git")
	os.MkdirAll(repoPath, 0755)

	d := storage.Dir(dir)
	if d != filepath.Join(dir, ".git", "autopick") {
		t.Fatalf("unexpected dir: %s", d)
	}
	// ensure we can write there
	if err := storage.Save(d, "test.json", testData{Name: "works"}); err != nil {
		t.Fatalf("Save to storage dir failed: %v", err)
	}
}
