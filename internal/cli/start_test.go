package cli_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fajrulaulia/git-autopick/internal/config"
	"github.com/fajrulaulia/git-autopick/internal/session"
	"github.com/fajrulaulia/git-autopick/internal/storage"
)

var binPath string

func TestMain(m *testing.M) {
	// Build the binary once
	dir, _ := os.Getwd()
	// go up to project root
	bin := filepath.Join(dir, "..", "..", "git-autopick-test")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/git-autopick/")
	cmd.Dir = filepath.Join(dir, "..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build failed: %v\n%s", err, out)
		os.Exit(1)
	}
	binPath = bin

	code := m.Run()
	os.Remove(bin)
	os.Exit(code)
}

func setupGitDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}

	run("init")
	run("config", "user.email", "test@test.com")
	run("config", "user.name", "Test")
	run("checkout", "-b", "development")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test"), 0644)
	run("add", ".")
	run("commit", "-m", "initial")
	run("checkout", "-b", "staging")
	run("checkout", "development")

	return dir
}

func TestStatusCommand(t *testing.T) {
	dir := setupGitDir(t)
	storeDir := storage.Dir(dir)

	cfg := config.NewManager(storeDir)
	cfg.Create(config.Config{Source: "development", Mirror: "staging"})
	sm := session.NewManager(storeDir)
	sm.Create("development", "staging")

	cmd := exec.Command(binPath, "status")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("status failed: %v\n%s", err, out)
	}

	output := string(out)
	if !strings.Contains(output, "development") {
		t.Fatalf("expected 'development' in output: %s", output)
	}
	if !strings.Contains(output, "staging") {
		t.Fatalf("expected 'staging' in output: %s", output)
	}
	if !strings.Contains(output, "RUNNING") {
		t.Fatalf("expected 'RUNNING' in output: %s", output)
	}
}

func TestStopCommand(t *testing.T) {
	dir := setupGitDir(t)
	storeDir := storage.Dir(dir)

	cfg := config.NewManager(storeDir)
	cfg.Create(config.Config{Source: "development", Mirror: "staging"})
	sm := session.NewManager(storeDir)
	sm.Create("development", "staging")

	cmd := exec.Command(binPath, "stop")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("stop failed: %v\n%s", err, out)
	}

	if cfg.Exists() {
		t.Fatal("config should be deleted after stop")
	}
	if sm.Exists() {
		t.Fatal("session should be deleted after stop")
	}
}

func TestQueueCommand(t *testing.T) {
	dir := setupGitDir(t)

	cmd := exec.Command(binPath, "queue")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("queue failed: %v\n%s", err, out)
	}

	if !strings.Contains(string(out), "empty") {
		t.Fatalf("expected 'empty' in output: %s", out)
	}
}
