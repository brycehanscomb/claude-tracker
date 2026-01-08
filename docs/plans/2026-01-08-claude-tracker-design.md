# Claude Tracker Design

A daemon that tracks Claude Code session state across tmux panes, exposing data via Unix socket API.

## Overview

**Problem:** No easy way to programmatically monitor Claude Code session activity across multiple terminal sessions.

**Solution:** A lightweight Go daemon that:
- Receives lifecycle events from Claude Code hooks
- Polls tmux panes for detailed activity state
- Exposes session data via Unix socket HTTP API

## Architecture

```
┌─────────────────┐         ┌──────────────────────┐
│  Claude Code    │         │   claude-tracker     │
│   (per pane)    │         │      daemon          │
│                 │  hooks  │                      │
│  SessionStart ──┼────────►│  Session Registry    │
│  PreToolUse  ───┼────────►│                      │
│  PostToolUse ───┼────────►│  State Poller ───────┼──► tmux capture-pane
│  Stop ──────────┼────────►│                      │
└─────────────────┘         │  Unix Socket API     │
                            └──────────┬───────────┘
                                       │
                         ~/.claude-tracker/claude-tracker.sock
                                       │
                            ┌──────────▼───────────┐
                            │   Client programs    │
                            │   (dashboards,       │
                            │    status bars, etc) │
                            └──────────────────────┘
```

**Flow:**
1. Daemon starts, listens on Unix socket
2. Claude Code sessions register via `SessionStart` hook (sends pane ID, working dir, project)
3. Daemon polls registered tmux panes every 2-5 seconds for activity state
4. Tool hooks (`PreToolUse`, `PostToolUse`) update state immediately
5. `SessionEnd` hook marks session as `ended`, removed after configurable timeout
6. Clients query socket for current state

## Operating Modes

### tmux mode
- Full functionality with pane content inspection
- Detailed state detection including question/clarification detection
- Enabled when `$TMUX_PANE` is available at registration

### hooks_only mode
- Degraded mode when running outside tmux
- Only hook-derived state transitions
- Coarser state granularity (e.g., `waiting_for_response` instead of `waiting_for_clarification`)

## Data Model

### Session Object

```json
{
  "id": "sess_a1b2c3",
  "mode": "tmux",
  "tmux_pane": "%5",
  "pid": 12345,
  "working_dir": "/Users/bryce/Dev/myproject",
  "project_name": "myproject",
  "started_at": "2026-01-08T10:30:00Z",
  "state": "waiting_for_input",
  "state_updated_at": "2026-01-08T10:35:22Z",
  "ended_at": null
}
```

### States

| State | Description | Detection | Mode |
|-------|-------------|-----------|------|
| `thinking` | Claude is generating a response | After `UserPromptSubmit`, before `Stop` | Both |
| `tool_running` | A tool is executing | Between `PreToolUse` and `PostToolUse` | Both |
| `waiting_for_approval` | Tool permission dialog shown | `PermissionRequest` hook | Both |
| `waiting_for_elicitation` | MCP elicitation dialog shown | `Notification` with `elicitation_dialog` | Both |
| `waiting_for_response` | Claude finished (coarse state) | `Stop` hook (hooks_only fallback) | hooks_only |
| `waiting_for_clarification` | Claude asked a question | `Stop` + pane shows question | tmux |
| `waiting_for_input` | Ready for next user prompt | `Stop` + pane shows prompt, no question | tmux |
| `idle` | Session idle for 60+ seconds | `Notification` with `idle_prompt` | Both |
| `ended` | Session terminated | `SessionEnd` hook | Both |
| `disconnected` | Pane exists but Claude process gone | Pane inspection | tmux |

## API

### Endpoints (HTTP-over-Unix-socket)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/sessions` | List all active sessions |
| GET | `/sessions/:id` | Get specific session |
| POST | `/sessions` | Register new session (called by hook) |
| PATCH | `/sessions/:id` | Update session state (called by hook) |
| DELETE | `/sessions/:id` | Mark session ended (called by hook) |
| GET | `/openapi.json` | OpenAPI specification |
| GET | `/help` | Human-readable endpoint list |

### Example Queries

```bash
# List all sessions
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions

# Get specific session
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions/sess_a1b2c3

# Filter by state
curl --unix-socket ~/.claude-tracker/claude-tracker.sock "http://localhost/sessions?state=thinking"
```

## Claude Code Hooks

### Configuration

Add to `~/.claude/settings.json`:

```json
{
  "hooks": {
    "SessionStart": [{ "command": "claude-tracker register" }],
    "SessionEnd": [{ "command": "claude-tracker end" }],
    "Stop": [{ "command": "claude-tracker stop" }],
    "SubagentStop": [{ "command": "claude-tracker subagent-stop" }],
    "PreToolUse": [{ "command": "claude-tracker tool-start" }],
    "PostToolUse": [{ "command": "claude-tracker tool-end" }],
    "PermissionRequest": [{ "command": "claude-tracker permission-request" }],
    "Notification": [{ "command": "claude-tracker notification" }],
    "UserPromptSubmit": [{ "command": "claude-tracker user-prompt" }],
    "PreCompact": [{ "command": "claude-tracker pre-compact" }]
  }
}
```

### Hook Commands

Each hook command:
- Reads hook data from stdin (JSON)
- Has access to environment variables (`$TMUX_PANE`, `$CLAUDE_PROJECT_DIR`, etc.)
- Sends update to daemon via Unix socket
- Exits quickly (non-blocking)

## Tmux Pane Inspection

### Capture Method

```bash
tmux capture-pane -t %5 -p -S -50
```

### Detection Patterns

| Pattern | State |
|---------|-------|
| Spinner/thinking indicator | `thinking` |
| Prompt with question in preceding lines | `waiting_for_clarification` |
| Prompt at end, no question detected | `waiting_for_input` |
| `Allow?` / `[Y/n]` patterns | `waiting_for_approval` (backup) |
| Claude process not in pane's process tree | `disconnected` |

### Question Detection Heuristics

- Lines ending with `?`
- Phrases: "Would you like", "Should I", "Do you want", "Which option"
- Multiple choice patterns (A/B/C or numbered lists followed by prompt)

### Polling Frequency

- Every 2 seconds when `thinking` or `tool_running`
- Every 5 seconds when `waiting_*`
- Stop polling when `ended` or `disconnected`

## Daemon Lifecycle

### Commands

```bash
# Start daemon (foreground)
claude-tracker daemon

# Start daemon (background)
claude-tracker daemon --daemonize

# Check status
claude-tracker status

# Stop daemon
claude-tracker shutdown
```

### Auto-start (macOS)

launchd plist at `~/Library/LaunchAgents/com.claude-tracker.plist`

### Session Cleanup

- Sessions marked `ended` kept for 5 minutes (configurable via `--cleanup-delay`)
- Optional: write ended sessions to `~/.claude-tracker/history.jsonl`

### Crash Recovery

On startup, daemon scans for running Claude processes in tmux and re-registers orphaned sessions with `mode: "recovered"`.

## CLI & Discoverability

### Help System

```bash
claude-tracker --help              # Overview + all commands
claude-tracker daemon --help       # Subcommand-specific help
claude-tracker register --help     # Hook command help
```

### Shell Completion

```bash
# Generate completion scripts
claude-tracker completion bash > /usr/local/etc/bash_completion.d/claude-tracker
claude-tracker completion zsh > ~/.zsh/completions/_claude-tracker

# Completes subcommands, flags, session IDs
claude-tracker query <TAB>  # Lists active session IDs
```

### Machine-Readable Output

```bash
# All commands support --json
claude-tracker status --json
claude-tracker list --json

# Auto-detects pipe, outputs JSON
claude-tracker list | jq .
```

## Project Structure

```
claude-tracker/
├── cmd/
│   └── claude-tracker/
│       └── main.go           # CLI entry point
├── internal/
│   ├── daemon/
│   │   ├── daemon.go         # Main daemon loop
│   │   ├── server.go         # Unix socket HTTP server
│   │   └── poller.go         # Tmux pane polling
│   ├── session/
│   │   ├── session.go        # Session struct & methods
│   │   ├── registry.go       # In-memory session store
│   │   └── state.go          # State enum & transitions
│   ├── tmux/
│   │   └── tmux.go           # Tmux integration
│   └── hooks/
│       └── handlers.go       # CLI subcommand handlers
├── api/
│   └── api.go                # HTTP handlers
├── docs/
│   ├── API.md                # Full API reference
│   ├── HOOKS.md              # Hook setup guide
│   ├── STATES.md             # State machine docs
│   └── INTEGRATION.md        # Integration examples
├── go.mod
├── go.sum
└── README.md
```

## Security

- **Unix socket only** - No network exposure, no browser attack surface
- **File permissions** - Socket readable only by owner
- **No sensitive data** - Tracks metadata and state, not conversation content

## Future Scope (Not Included)

- Dashboard UI
- Persistent history database
- Remote access / multi-machine sync
- Metrics/analytics aggregation
