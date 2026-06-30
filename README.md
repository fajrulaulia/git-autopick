# git-autopick

**Automate `git cherry-pick` between branches — one mirror pair at a time.**

Stop manually cherry-picking every commit from `development` to `staging`.
`git-autopick` tracks what's been mirrored, discovers new commits, and
cherry-picks them one-by-one with conflict safety.

---

## Features

- **Single mirror pair** — one source branch → one mirror branch per session
- **Automatic discovery** — finds new commits since last mirrored commit
- **FIFO queue** — commits are ordered and persisted to disk
- **Conflict safety** — stops on conflict, resumes without replaying successes
- **State machine** — `RUNNING → DISCOVER → QUEUE → PROCESS → (SUCCESS | CONFLICT)`
- **Lock-protected** — file lock prevents concurrent sync operations
- **Zero git manipulation** — all operations through `git` CLI (`os/exec`)
- **Logging** — structured logs written to `.git/autopick/logs/autopick.log`

---

## Installation

### Prerequisites

- Go 1.25+
- Git

### Install via `go install`

```bash
go install github.com/fajrulaulia/git-autopick/cmd/git-autopick@latest
```

### Build from source

```bash
git clone https://github.com/fajrulaulia/git-autopick
cd git-autopick
go build -o git-autopick ./cmd/git-autopick/
```

Then place the binary somewhere in your `PATH`.

---

## Usage

### Start a session

Run `start` while you are on the source branch. For example, to mirror new
commits from `development` into `staging`:

```bash
git checkout development
git autopick start --mirror staging
```

Validates the repository, detects the current branch as source, confirms the
mirror branch exists, and creates the session.

### Sync new commits

Create or pull commits on the source branch, then run:

```bash
git autopick sync
```

Checks out the source branch, discovers commits since the last mirrored
commit, queues them, checks out the mirror branch, and cherry-picks one at a
time. After each successful cherry-pick, `lastMirrored` advances so the same
commit is never replayed.

If sync reports no new commits, check the active source/mirror pair with
`git autopick status`. It is expected when the source branch has no commits
after the shared base with the mirror branch, or after all source commits have
already been mirrored.

### Resume after conflict

```bash
git autopick resume
```

If `cherry-pick` hits a conflict, the session enters `WAITING` state and the
conflicting commit stays in queue. `resume` sets state back to `RUNNING` and
re-processes the queue from where it stopped.

### Stop session

```bash
git autopick stop
```

Deletes config, session, and queue. Start fresh with `start --mirror ...`.

### Status

```bash
git autopick status
```

Output:

```
Source:      development
Mirror:      staging
State:       RUNNING
Pending:     3
Last Mirrored: abc1234
```

### Queue

```bash
git autopick queue
```

Lists pending commits with their status (`WAITING`, `PROCESSING`, `SUCCESS`,
`FAILED`).

### Logs

```bash
git autopick logs
```

Dumps the session log. Supports `--tail -n 20` and `--follow`.

### Doctor

```bash
git autopick doctor
```

Runs diagnostics:

- Git installed
- Repository is valid
- Session active
- Queue state
- Config integrity
- Source and mirror branches exist

---

## How It Works

### Architecture

```
┌──────────────────────────────────────────────────┐
│  CLI (Cobra)                                     │
│  start  stop  sync  resume  status  queue  logs  │
└──────────┬───────────────────────────────────────┘
           │
┌──────────▼──────┐     ┌─────────────────────────┐
│  Mirror Engine  │────▶│  Git Adapter (os/exec)  │
│  Sync / Resume  │     │  checkout, cherry-pick  │
│  Stop / Start   │     │  rev-list, status, etc  │
└──────────┬──────┘     └─────────────────────────┘
           │
    ┌──────┼──────┐
    ▼      ▼      ▼
┌──────┐┌──────┐┌──────┐
│Config││Queue ││Session│
│JSON  ││JSON  ││JSON   │
└──────┘└──────┘└──────┘
```

### Data Flow (Sync)

```
Load Session
      │
Load Queue
      │
Read Source Branch
      │
Discover Commits (rev-list)
      │
Queue Commit (FIFO)
      │
Cherry-Pick to Mirror
      │
  ┌───┴───┐
YES       NO (Conflict)
  │         │
Update      Re-queue Commit
Session     Save Session (WAITING)
Remove      │
Queue       Return
Item
  │
Next Commit
```

### File Layout

```
.git/
  autopick/
    config.json       # Source/mirror config
    session.json      # Active session state
    queue.json        # Pending commits (FIFO)
    lock              # File lock
    logs/
      autopick.log    # Structured session log
```

### State Machine

Normal flow:

```
START → RUNNING → DISCOVER → QUEUE → PROCESS → SUCCESS → RUNNING
```

Conflict flow:

```
RUNNING → PROCESS → CONFLICT → WAITING → (resume) → RUNNING
```

---

## Commands Reference

| Command | Description |
|---------|-------------|
| `start --mirror <branch>` | Start a new session |
| `stop` | Stop and clean up session |
| `sync` | Discover and cherry-pick new commits |
| `resume` | Resume after a conflict |
| `status` | Show session state |
| `queue` | List pending commits |
| `logs` | Show session logs |
| `doctor` | Run diagnostics |

---

## Project Structure

```
cmd/git-autopick/main.go     # Entry point
internal/
  cli/                       # Cobra CLI commands
  engine/                    # Mirror engine (sync, resume, process)
  git/                       # Git adapter (os/exec)
  session/                   # Session manager
  queue/                     # FIFO queue manager
  config/                    # Config manager
  storage/                   # JSON persistence
  logger/                    # Structured logging (slog)
  lock/                      # File lock
```

---

## Development

```bash
# Build
go build -o git-autopick ./cmd/git-autopick/

# Test
go test ./... -v -count=1 -timeout 120s

# Vet
go vet ./...
```

---

## License

MIT
