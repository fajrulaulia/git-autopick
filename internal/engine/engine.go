package engine

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/fajrulaulia/git-autopick/internal/config"
	"github.com/fajrulaulia/git-autopick/internal/git"
	"github.com/fajrulaulia/git-autopick/internal/lock"
	"github.com/fajrulaulia/git-autopick/internal/queue"
	"github.com/fajrulaulia/git-autopick/internal/session"
)

type Engine interface {
	Start(ctx context.Context, mirror string) error
	Sync(ctx context.Context) error
	Resume(ctx context.Context) error
	Stop(ctx context.Context) error
}

type MirrorEngine struct {
	cfg     *config.Manager
	session *session.Manager
	queue   *queue.Manager
	git     git.Adapter
	lock    *lock.Lock
}

func NewMirrorEngine(cfg *config.Manager, sm *session.Manager, qm *queue.Manager, ga git.Adapter, l *lock.Lock) *MirrorEngine {
	return &MirrorEngine{
		cfg:     cfg,
		session: sm,
		queue:   qm,
		git:     ga,
		lock:    l,
	}
}

func (e *MirrorEngine) Start(ctx context.Context, mirror string) error {
	if e.session.Exists() || e.cfg.Exists() {
		return fmt.Errorf("session already exists: use 'stop' first")
	}

	current, err := e.git.CurrentBranch(ctx)
	if err != nil {
		return fmt.Errorf("detect current branch: %w", err)
	}

	mirrorExists, err := e.git.BranchExists(ctx, mirror)
	if err != nil {
		return fmt.Errorf("check mirror branch: %w", err)
	}
	if !mirrorExists {
		return fmt.Errorf("mirror branch '%s' does not exist", mirror)
	}

	clean, err := e.git.IsClean(ctx)
	if err != nil {
		return fmt.Errorf("check working tree: %w", err)
	}
	if !clean {
		return fmt.Errorf("working tree is not clean: commit or stash changes first")
	}

	cfg := config.Config{
		Source:   current,
		Mirror:   mirror,
		AutoSync: true,
	}

	if err := e.cfg.Create(cfg); err != nil {
		return fmt.Errorf("create config: %w", err)
	}

	if err := e.session.Create(cfg.Source, cfg.Mirror); err != nil {
		e.cfg.Delete()
		return fmt.Errorf("create session: %w", err)
	}

	slog.Info("session started",
		"source", cfg.Source,
		"mirror", cfg.Mirror,
	)
	return nil
}

func (e *MirrorEngine) Sync(ctx context.Context) error {
	if err := e.lock.Acquire(); err != nil {
		return err
	}
	defer e.lock.Release()

	if !e.session.Exists() {
		return fmt.Errorf("no active session: use 'start' first")
	}

	sess, err := e.session.Load()
	if err != nil {
		return fmt.Errorf("load session: %w", err)
	}

	if sess.State == session.StateWaiting {
		return fmt.Errorf("session is WAITING due to conflict: use 'resume' first")
	}

	slog.Info("sync started",
		"source", sess.Source,
		"mirror", sess.Mirror,
	)

	discovered, err := e.discoverCommits(ctx, sess)
	if err != nil {
		return err
	}

	if len(discovered) == 0 {
		slog.Info("no new commits to sync")
		return nil
	}

	slog.Info("commits discovered", "count", len(discovered))

	for _, commit := range discovered {
		if err := e.queue.Push(commit); err != nil {
			return fmt.Errorf("queue commit %s: %w", commit, err)
		}
	}

	return e.processQueue(ctx, sess)
}

func (e *MirrorEngine) Resume(ctx context.Context) error {
	if err := e.lock.Acquire(); err != nil {
		return err
	}
	defer e.lock.Release()

	if !e.session.Exists() {
		return fmt.Errorf("no active session: use 'start' first")
	}

	sess, err := e.session.Load()
	if err != nil {
		return fmt.Errorf("load session: %w", err)
	}

	sess.State = session.StateRunning
	if err := e.session.Save(sess); err != nil {
		return fmt.Errorf("update session: %w", err)
	}

	slog.Info("resume started",
		"source", sess.Source,
		"mirror", sess.Mirror,
	)

	return e.processQueue(ctx, sess)
}

func (e *MirrorEngine) Stop(ctx context.Context) error {
	if err := e.lock.Acquire(); err != nil {
		return err
	}
	defer e.lock.Release()

	e.cfg.Delete()
	e.session.Delete()
	e.queue.Delete()

	slog.Info("session stopped")
	return nil
}
