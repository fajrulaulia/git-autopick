package engine

import (
	"context"
	"fmt"
	"log/slog"
)

func (e *MirrorEngine) continueQueue(ctx context.Context) error {
	pending, err := e.queue.ResumePending()
	if err != nil {
		return fmt.Errorf("resume pending: %w", err)
	}

	if len(pending) == 0 {
		slog.Info("no pending commits to resume")
		return nil
	}

	slog.Info("resuming pending commits", "count", len(pending))

	sess, err := e.session.Load()
	if err != nil {
		return fmt.Errorf("load session: %w", err)
	}

	return e.processQueue(ctx, sess)
}
