package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type RepositoryStatus struct {
	IsClean bool
}

type Adapter interface {
	CurrentBranch(ctx context.Context) (string, error)
	Checkout(ctx context.Context, branch string) error
	CherryPick(ctx context.Context, commit string) error
	CherryPickContinue(ctx context.Context) error
	CherryPickAbort(ctx context.Context) error
	RevList(ctx context.Context, from, to string) ([]string, error)
	MergeBase(ctx context.Context, left, right string) (string, error)
	Status(ctx context.Context) (RepositoryStatus, error)
	BranchExists(ctx context.Context, branch string) (bool, error)
	IsClean(ctx context.Context) (bool, error)
}

type GitAdapter struct {
	repoPath string
}

func NewAdapter(repoPath string) *GitAdapter {
	return &GitAdapter{repoPath: repoPath}
}

func (g *GitAdapter) run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = g.repoPath
	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))
	if err != nil {
		return output, fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, output)
	}
	return output, nil
}

func (g *GitAdapter) CurrentBranch(ctx context.Context) (string, error) {
	return g.run(ctx, "rev-parse", "--abbrev-ref", "HEAD")
}

func (g *GitAdapter) Checkout(ctx context.Context, branch string) error {
	_, err := g.run(ctx, "checkout", branch)
	return err
}

func (g *GitAdapter) CherryPick(ctx context.Context, commit string) error {
	_, err := g.run(ctx, "cherry-pick", commit)
	return err
}

func (g *GitAdapter) CherryPickContinue(ctx context.Context) error {
	_, err := g.run(ctx, "cherry-pick", "--continue")
	return err
}

func (g *GitAdapter) CherryPickAbort(ctx context.Context) error {
	_, err := g.run(ctx, "cherry-pick", "--abort")
	return err
}

func (g *GitAdapter) RevList(ctx context.Context, from, to string) ([]string, error) {
	out, err := g.run(ctx, "rev-list", "--ancestry-path", fmt.Sprintf("%s..%s", from, to))
	if err != nil {
		return nil, err
	}
	if out == "" {
		return []string{}, nil
	}
	return strings.Split(out, "\n"), nil
}

func (g *GitAdapter) MergeBase(ctx context.Context, left, right string) (string, error) {
	return g.run(ctx, "merge-base", left, right)
}

func (g *GitAdapter) Status(ctx context.Context) (RepositoryStatus, error) {
	out, err := g.run(ctx, "status", "--porcelain")
	if err != nil {
		return RepositoryStatus{}, err
	}
	return RepositoryStatus{IsClean: out == ""}, nil
}

func (g *GitAdapter) BranchExists(ctx context.Context, branch string) (bool, error) {
	_, err := g.run(ctx, "rev-parse", "--verify", "refs/heads/"+branch)
	if err != nil {
		// If the branch doesn't exist, rev-parse returns non-zero
		return false, nil
	}
	return true, nil
}

func (g *GitAdapter) IsClean(ctx context.Context) (bool, error) {
	s, err := g.Status(ctx)
	if err != nil {
		return false, err
	}
	return s.IsClean, nil
}
