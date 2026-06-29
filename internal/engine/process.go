package engine

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/fajrulaulia/git-autopick/internal/queue"
	"github.com/fajrulaulia/git-autopick/internal/session"
)

func (e *MirrorEngine) processQueue(ctx context.Context, sess *session.Session) error {
	for {
		item, err := e.queue.Pop()
		if err != nil {
			return fmt.Errorf("pop queue: %w", err)
		}
		if item == nil {
			break
		}

		if err := e.processCommit(ctx, sess, item); err != nil {
			return err
		}
	}

	return nil
}

func (e *MirrorEngine) processCommit(ctx context.Context, sess *session.Session, item *queue.Item) error {
	// Checkout mirror branch first
	if err := e.git.Checkout(ctx, sess.Mirror); err != nil {
		return fmt.Errorf("checkout mirror %s: %w", sess.Mirror, err)
	}

	slog.Info("cherry-picking commit", "commit", item.Commit)

	if err := e.git.CherryPick(ctx, item.Commit); err != nil {
		// Check if it's a conflict
		if isConflictError(err) {
			slog.Warn("conflict detected", "commit", item.Commit)

			// Checkout source branch to leave repo in known state
			if cerr := e.git.Checkout(ctx, sess.Source); cerr != nil {
				return fmt.Errorf("checkout source after conflict: %w", cerr)
			}

			// Re-push the commit back to queue for retry
			if qerr := e.queue.Push(item.Commit); qerr != nil {
				return fmt.Errorf("re-queue after conflict: %w", qerr)
			}

			// Set session to WAITING
			sess.State = session.StateWaiting
			if serr := e.session.Save(sess); serr != nil {
				return fmt.Errorf("save session after conflict: %w", serr)
			}

			return ConflictError{Commit: item.Commit}
		}

		return fmt.Errorf("cherry-pick %s: %w", item.Commit, err)
	}

	// Cherry-pick succeeded — update session
	if err := e.session.UpdateLastMirrored(item.Commit); err != nil {
		return fmt.Errorf("update lastMirrored: %w", err)
	}

	// Go back to source branch
	if err := e.git.Checkout(ctx, sess.Source); err != nil {
		return fmt.Errorf("checkout source %s: %w", sess.Source, err)
	}

	slog.Info("cherry-pick succeeded", "commit", item.Commit)

	return nil
}

func isConflictError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "cherry-pick") &&
		(strings.Contains(msg, "conflict") ||
			strings.Contains(msg, "could not apply") ||
			strings.Contains(msg, "CONFLICT"))
}

type ConflictError struct {
	Commit string
}

func (e ConflictError) Error() string {
	return fmt.Sprintf("conflict while cherry-picking commit %s", e.Commit)
}
