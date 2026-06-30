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
		// On the first sync, use the fork point between source and mirror.
		// The mirror branch may already have its own commits, so using the
		// mirror tip directly can make `git rev-list --ancestry-path` return
		// no commits even when source has commits after the shared base.
		var err error
		from, err = e.git.MergeBase(ctx, sess.Mirror, sess.Source)
		if err != nil {
			return nil, fmt.Errorf("merge-base %s %s: %w", sess.Mirror, sess.Source, err)
		}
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
