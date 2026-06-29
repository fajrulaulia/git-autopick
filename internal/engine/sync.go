package engine

import (
	"context"
	"fmt"

	"github.com/fajrulaulia/git-autopick/internal/session"
)

func (e *MirrorEngine) discoverCommits(ctx context.Context, sess *session.Session) ([]string, error) {
	// First checkout source branch to get latest commits
	if err := e.git.Checkout(ctx, sess.Source); err != nil {
		return nil, fmt.Errorf("checkout source %s: %w", sess.Source, err)
	}

	from := sess.LastMirrored
	if from == "" {
		// find the merge-base between source and mirror
		from = sess.Mirror
	}

	commits, err := e.git.RevList(ctx, from, sess.Source)
	if err != nil {
		return nil, fmt.Errorf("rev-list %s..%s: %w", from, sess.Source, err)
	}

	// reverse so oldest commit first (chronological order)
	for i, j := 0, len(commits)-1; i < j; i, j = i+1, j-1 {
		commits[i], commits[j] = commits[j], commits[i]
	}

	return commits, nil
}
