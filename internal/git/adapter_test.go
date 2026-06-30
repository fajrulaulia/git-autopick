package git_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fajrulaulia/git-autopick/internal/git"
)

func setupGitRepo(t *testing.T) string {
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

	// initial commit on main
	run("checkout", "-b", "main")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test"), 0644)
	run("add", ".")
	run("commit", "-m", "initial commit")

	return dir
}

func TestCurrentBranch(t *testing.T) {
	dir := setupGitRepo(t)
	a := git.NewAdapter(dir)
	ctx := context.Background()

	branch, err := a.CurrentBranch(ctx)
	if err != nil {
		t.Fatalf("CurrentBranch failed: %v", err)
	}

	if branch != "main" {
		t.Fatalf("expected main, got %s", branch)
	}
}

func TestBranchExists(t *testing.T) {
	dir := setupGitRepo(t)
	a := git.NewAdapter(dir)
	ctx := context.Background()

	exists, err := a.BranchExists(ctx, "main")
	if err != nil {
		t.Fatalf("BranchExists failed: %v", err)
	}
	if !exists {
		t.Fatal("main should exist")
	}

	exists, err = a.BranchExists(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("BranchExists failed: %v", err)
	}
	if exists {
		t.Fatal("nonexistent should not exist")
	}
}

func TestCheckout(t *testing.T) {
	dir := setupGitRepo(t)
	a := git.NewAdapter(dir)
	ctx := context.Background()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}

	// create another branch
	run("checkout", "-b", "staging")

	if err := a.Checkout(ctx, "main"); err != nil {
		t.Fatalf("Checkout failed: %v", err)
	}

	branch, _ := a.CurrentBranch(ctx)
	if branch != "main" {
		t.Fatalf("expected main, got %s", branch)
	}
}

func TestRevList(t *testing.T) {
	dir := setupGitRepo(t)
	a := git.NewAdapter(dir)
	ctx := context.Background()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}

	// create staging branch
	run("checkout", "-b", "staging")
	initialHash := strings.TrimSpace(func() string {
		out, _ := exec.Command("git", "-C", dir, "rev-parse", "HEAD").CombinedOutput()
		return string(out)
	}())

	// go back to main, add new commits
	run("checkout", "main")
	os.WriteFile(filepath.Join(dir, "file1.txt"), []byte("a"), 0644)
	run("add", ".")
	run("commit", "-m", "commit 1")
	os.WriteFile(filepath.Join(dir, "file2.txt"), []byte("b"), 0644)
	run("add", ".")
	run("commit", "-m", "commit 2")

	// rev-list from staging..main should give 2 commits
	commits, err := a.RevList(ctx, initialHash, "main")
	if err != nil {
		t.Fatalf("RevList failed: %v", err)
	}

	if len(commits) != 2 {
		t.Fatalf("expected 2 commits, got %d: %v", len(commits), commits)
	}
}

func TestMergeBase(t *testing.T) {
	dir := setupGitRepo(t)
	a := git.NewAdapter(dir)
	ctx := context.Background()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}

	base := strings.TrimSpace(func() string {
		out, _ := exec.Command("git", "-C", dir, "rev-parse", "HEAD").CombinedOutput()
		return string(out)
	}())

	run("checkout", "-b", "staging")
	os.WriteFile(filepath.Join(dir, "staging.txt"), []byte("staging"), 0644)
	run("add", ".")
	run("commit", "-m", "staging commit")

	run("checkout", "main")
	os.WriteFile(filepath.Join(dir, "main.txt"), []byte("main"), 0644)
	run("add", ".")
	run("commit", "-m", "main commit")

	got, err := a.MergeBase(ctx, "staging", "main")
	if err != nil {
		t.Fatalf("MergeBase failed: %v", err)
	}
	if got != base {
		t.Fatalf("expected merge-base %s, got %s", base, got)
	}
}

func TestStatus(t *testing.T) {
	dir := setupGitRepo(t)
	a := git.NewAdapter(dir)
	ctx := context.Background()

	s, err := a.Status(ctx)
	if err != nil {
		t.Fatalf("Status failed: %v", err)
	}

	if !s.IsClean {
		t.Fatal("repo should be clean")
	}
}

func TestIsClean(t *testing.T) {
	dir := setupGitRepo(t)
	a := git.NewAdapter(dir)
	ctx := context.Background()

	clean, err := a.IsClean(ctx)
	if err != nil {
		t.Fatalf("IsClean failed: %v", err)
	}
	if !clean {
		t.Fatal("repo should be clean")
	}
}
