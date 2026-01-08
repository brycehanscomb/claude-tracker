# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Development Commands

```bash
# Build the binary
go build -o claude-tracker ./cmd/claude-tracker

# Run tests
go test ./...

# Run a single test
go test ./internal/session -run TestSessionState

# Run tests with verbose output
go test -v ./...

# Install locally
go install ./cmd/claude-tracker
```

## Architecture

This is a Go CLI tool that tracks Claude Code session states via hooks and tmux pane inspection, exposing state via a Unix socket HTTP API.

### Core Flow

1. **Daemon** (`internal/daemon/daemon.go`) - Orchestrates everything: starts the HTTP server, manages session cleanup, and runs the tmux poller
2. **Hooks** (`internal/hooks/hooks.go`) - Receives Claude Code hook events (SessionStart, Stop, ToolStart, etc.) and updates session state via the client
3. **Poller** (`internal/daemon/poller.go`) - Periodically inspects tmux pane content to detect state changes (thinking spinners, approval prompts, questions)

### Package Dependencies

```
cmd/claude-tracker/main.go
    ├── internal/daemon    (Server, Daemon, Poller)
    ├── internal/hooks     (Hook event handlers)
    ├── internal/client    (Unix socket HTTP client)
    └── internal/completion

internal/daemon
    ├── internal/session   (Session, State, Registry)
    └── internal/tmux      (Pane capture and state detection)

internal/hooks
    └── internal/client
```

### Key Types

- **Session** (`internal/session/session.go`) - Represents a tracked Claude Code session with ID, state, tmux pane, timestamps
- **State** (`internal/session/state.go`) - Enum of session states (thinking, tool_running, waiting_for_approval, etc.)
- **Registry** (`internal/session/registry.go`) - Thread-safe session storage with cleanup
- **Server** (`internal/daemon/server.go`) - HTTP server on Unix socket with REST API for sessions

### State Detection

The poller uses tmux pane content inspection (`internal/tmux/tmux.go`) to detect session state.

#### TUI Semantic Parsing

Claude Code's terminal UI has a consistent structure that we parse semantically:

```
[content...]
──────────────────────────────  (separator 1)
>                               (prompt line)
──────────────────────────────  (separator 2)
  ⏵⏵ accept edits on...         (footer: left=status, right=notices)
```

The `ParseTUI()` function extracts:
- **Content**: Everything above the first separator
- **PromptLine**: The line between the two separators (contains `>` and user input)
- **Footer**: The line below the second separator (UI status indicators)

This semantic approach is more reliable than pattern matching because it understands the TUI structure rather than searching for patterns that may appear in content.

#### Pattern-Based Detection (Fallback)

When TUI parsing fails (e.g., non-Claude Code terminals), we fall back to pattern matching:
- **Thinking**: Presence of spinner characters (⠋⠙⠹ etc.)
- **Approval**: Patterns like `[Y/n]`, `Allow?`, `Proceed?`
- **Question**: Patterns ending with `?` or phrases like "Would you like"
- **Prompt**: Lines matching `^>[\s\u00a0]*$` (handles non-breaking space after `>`)

### API Endpoints

The daemon exposes a REST API on `~/.claude-tracker/claude-tracker.sock`:
- `GET/POST /sessions` - List/create sessions
- `GET/PATCH/DELETE /sessions/:id` - Individual session operations
- `GET /help` - API documentation
- `GET /openapi.json` - OpenAPI spec
