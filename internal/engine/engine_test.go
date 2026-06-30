package engine_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fajrulaulia/git-autopick/internal/config"
	"github.com/fajrulaulia/git-autopick/internal/engine"
	"github.com/fajrulaulia/git-autopick/internal/git"
	"github.com/fajrulaulia/git-autopick/internal/lock"
	"github.com/fajrulaulia/git-autopick/internal/queue"
	"github.com/fajrulaulia/git-autopick/internal/session"
)

type testEnv struct {
	repoDir  string
	storeDir string
	cfg      *config.Manager
	session  *session.Manager
	queue    *queue.Manager
	git      git.Adapter
	eng      engine.Engine
}

func setupEngineTest(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	storeDir := filepath.Join(dir, ".git", "autopick")
	os.MkdirAll(storeDir, 0755)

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

	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# dev"), 0644)
	run("add", ".")
	run("commit", "-m", "initial commit on dev")

	run("checkout", "-b", "staging")
	run("checkout", "development")

	cfg := config.NewManager(storeDir)
	sm := session.NewManager(storeDir)
	qm := queue.NewManager(storeDir)
	ga := git.NewAdapter(dir)
	l := lock.New(storeDir)

	eng := engine.NewMirrorEngine(cfg, sm, qm, ga, l)

	return &testEnv{
		repoDir:  dir,
		storeDir: storeDir,
		cfg:      cfg,
		session:  sm,
		queue:    qm,
		git:      ga,
		eng:      eng,
	}
}

func (e *testEnv) gitRun(args ...string) {
	cmd := exec.Command("git", args...)
	cmd.Dir = e.repoDir
	if out, err := cmd.CombinedOutput(); err != nil {
		panic("git " + strings.Join(args, " ") + ": " + string(out))
	}
}

func TestSyncNoCommit(t *testing.T) {
	e := setupEngineTest(t)
	ctx := context.Background()

	e.cfg.Create(config.Config{Source: "development", Mirror: "staging"})
	e.session.Create("development", "staging")

	if err := e.eng.Sync(ctx); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
}

func TestSyncSingleCommit(t *testing.T) {
	e := setupEngineTest(t)
	ctx := context.Background()

	e.cfg.Create(config.Config{Source: "development", Mirror: "staging"})
	e.session.Create("development", "staging")

	os.WriteFile(filepath.Join(e.repoDir, "file1.txt"), []byte("a"), 0644)
	e.gitRun("add", ".")
	e.gitRun("commit", "-m", "first commit")

	if err := e.eng.Sync(ctx); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}

	sess, _ := e.session.Load()
	if sess.LastMirrored == "" {
		t.Fatal("lastMirrored should be set")
	}

	if !e.queue.Empty() {
		t.Fatal("queue should be empty after sync")
	}
}

func TestSyncMultipleCommits(t *testing.T) {
	e := setupEngineTest(t)
	ctx := context.Background()

	e.cfg.Create(config.Config{Source: "development", Mirror: "staging"})
	e.session.Create("development", "staging")

	for i := 0; i < 3; i++ {
		name := filepath.Join(e.repoDir, "file")
		os.WriteFile(name, []byte(string(rune('a'+i))), 0644)
		e.gitRun("add", ".")
		e.gitRun("commit", "-m", "commit")
	}

	if err := e.eng.Sync(ctx); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
}

func TestSyncFirstRunUsesMergeBaseWhenMirrorDiverged(t *testing.T) {
	e := setupEngineTest(t)
	ctx := context.Background()

	e.cfg.Create(config.Config{Source: "development", Mirror: "staging"})
	e.session.Create("development", "staging")

	// Add a mirror-only commit so the mirror tip is no longer an ancestor of
	// development. First sync must discover from the merge-base, not from the
	// divergent mirror tip.
	e.gitRun("checkout", "staging")
	os.WriteFile(filepath.Join(e.repoDir, "staging.txt"), []byte("staging-only"), 0644)
	e.gitRun("add", ".")
	e.gitRun("commit", "-m", "staging only")

	e.gitRun("checkout", "development")
	os.WriteFile(filepath.Join(e.repoDir, "dev.txt"), []byte("dev-only"), 0644)
	e.gitRun("add", ".")
	e.gitRun("commit", "-m", "development only")
	devCommit := strings.TrimSpace(func() string {
		out, _ := exec.Command("git", "-C", e.repoDir, "rev-parse", "HEAD").CombinedOutput()
		return string(out)
	}())

	if err := e.eng.Sync(ctx); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}

	sess, _ := e.session.Load()
	if sess.LastMirrored != devCommit {
		t.Fatalf("expected lastMirrored %s, got %s", devCommit, sess.LastMirrored)
	}

	e.gitRun("checkout", "staging")
	if _, err := os.Stat(filepath.Join(e.repoDir, "dev.txt")); err != nil {
		t.Fatalf("expected development commit to be cherry-picked to staging: %v", err)
	}
	if _, err := os.Stat(filepath.Join(e.repoDir, "staging.txt")); err != nil {
		t.Fatalf("expected staging-only commit to be preserved: %v", err)
	}
}

func TestResume(t *testing.T) {
	e := setupEngineTest(t)
	ctx := context.Background()

	e.cfg.Create(config.Config{Source: "development", Mirror: "staging"})
	e.session.Create("development", "staging")

	os.WriteFile(filepath.Join(e.repoDir, "file1.txt"), []byte("a"), 0644)
	e.gitRun("add", ".")
	e.gitRun("commit", "-m", "commit 1")

	if err := e.eng.Sync(ctx); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}

	os.WriteFile(filepath.Join(e.repoDir, "file2.txt"), []byte("b"), 0644)
	e.gitRun("add", ".")
	e.gitRun("commit", "-m", "commit 2")

	if err := e.eng.Sync(ctx); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
}

func TestStop(t *testing.T) {
	e := setupEngineTest(t)
	ctx := context.Background()

	e.cfg.Create(config.Config{Source: "development", Mirror: "staging"})
	e.session.Create("development", "staging")

	if err := e.eng.Stop(ctx); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if e.session.Exists() {
		t.Fatal("session should be deleted")
	}
	if e.cfg.Exists() {
		t.Fatal("config should be deleted")
	}
}
