package queue_test

import (
	"testing"

	"github.com/fajrulaulia/git-autopick/internal/queue"
)

func TestPush(t *testing.T) {
	dir := t.TempDir()
	m := queue.NewManager(dir)

	if err := m.Push("abc123"); err != nil {
		t.Fatalf("Push failed: %v", err)
	}

	if m.Empty() {
		t.Fatal("queue should not be empty")
	}
}

func TestPop(t *testing.T) {
	dir := t.TempDir()
	m := queue.NewManager(dir)

	m.Push("abc123")
	m.Push("def456")

	item, err := m.Pop()
	if err != nil {
		t.Fatalf("Pop failed: %v", err)
	}

	if item.Commit != "abc123" {
		t.Fatalf("expected abc123, got %s", item.Commit)
	}
}

func TestPeek(t *testing.T) {
	dir := t.TempDir()
	m := queue.NewManager(dir)

	m.Push("abc123")

	item, err := m.Peek()
	if err != nil {
		t.Fatalf("Peek failed: %v", err)
	}

	if item.Commit != "abc123" {
		t.Fatalf("expected abc123, got %s", item.Commit)
	}

	// Peek should not remove the item
	if m.Empty() {
		t.Fatal("queue should still have items after peek")
	}
}

func TestFIFO(t *testing.T) {
	dir := t.TempDir()
	m := queue.NewManager(dir)

	m.Push("first")
	m.Push("second")
	m.Push("third")

	item1, _ := m.Pop()
	item2, _ := m.Pop()
	item3, _ := m.Pop()

	if item1.Commit != "first" || item2.Commit != "second" || item3.Commit != "third" {
		t.Fatalf("FIFO order violated: %s, %s, %s", item1.Commit, item2.Commit, item3.Commit)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	m := queue.NewManager(dir)

	m.Push("abc123")
	m.Push("def456")

	// Create new manager with same dir to simulate reload
	m2 := queue.NewManager(dir)
	if err := m2.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if m2.Len() != 2 {
		t.Fatalf("expected 2 items, got %d", m2.Len())
	}
}

func TestEmptyQueue(t *testing.T) {
	dir := t.TempDir()
	m := queue.NewManager(dir)

	if !m.Empty() {
		t.Fatal("new queue should be empty")
	}

	item, err := m.Pop()
	if err != nil {
		t.Fatalf("Pop from empty queue: %v", err)
	}
	if item != nil {
		t.Fatal("Pop from empty should return nil")
	}
}

func TestDuplicatePush(t *testing.T) {
	dir := t.TempDir()
	m := queue.NewManager(dir)

	m.Push("abc123")
	m.Push("abc123") // duplicate

	if m.Len() != 1 {
		t.Fatalf("expected 1 item after duplicate push, got %d", m.Len())
	}
}

func TestResumePending(t *testing.T) {
	dir := t.TempDir()
	m := queue.NewManager(dir)

	m.Push("abc123")
	m.Push("def456")
	// processing state
	m.UpdateStatus("abc123", "PROCESSING")
	m.Push("ghi789")

	pending, err := m.ResumePending()
	if err != nil {
		t.Fatalf("ResumePending failed: %v", err)
	}

	if len(pending) != 3 {
		t.Fatalf("expected 3 pending items, got %d", len(pending))
	}
}
