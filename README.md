# claude-tracker

Track Claude Code sessions and their state exposing state via Unix socket API.

![claude-tracker screenshot](docs/screenshot.png)

This is used as the underlying engine for apps like [claude-top](https://github.com/brycehanscomb/claude-top).

## Features

- Real-time session state tracking via Claude Code hooks
- Tmux pane monitoring for automatic session detection
- Unix socket API for querying session state
- Shell completion for bash, zsh, and fish
- JSON output support for scripting

## Installation

### Using go install

```bash
go install github.com/brycehanscomb/claude-tracker/cmd/claude-tracker@latest
```

### Build from source

```bash
git clone https://github.com/brycehanscomb/claude-tracker.git
cd claude-tracker
go build -o claude-tracker ./cmd/claude-tracker
```

## Quick Start

### 1. Start the daemon

```bash
claude-tracker daemon
```

The daemon listens on `~/.claude-tracker/claude-tracker.sock` by default.

### 2. Configure Claude Code hooks

Add the following to `~/.claude/settings.json`:

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker register"
          }
        ]
      }
    ],
    "SessionEnd": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker end"
          }
        ]
      }
    ],
    "Stop": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker stop"
          }
        ]
      }
    ],
    "PreToolUse": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker tool-start"
          }
        ]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker tool-end"
          }
        ]
      }
    ],
    "PermissionRequest": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker permission-request"
          }
        ]
      }
    ],
    "Notification": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker notification"
          }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker user-prompt"
          }
        ]
      }
    ],
    "PreCompact": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker pre-compact"
          }
        ]
      }
    ],
    "SubagentStop": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "claude-tracker subagent-stop"
          }
        ]
      }
    ]
  }
}
```

### 3. Query sessions

```bash
# List sessions in table format
claude-tracker list

# List sessions as JSON
claude-tracker list --json

# Check daemon status
claude-tracker status

# Query via API directly
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions
```

## Session States

| State | Description |
|-------|-------------|
| `unknown` | Initial state before first update |
| `thinking` | Claude is processing/generating a response |
| `tool_running` | A tool is currently executing |
| `waiting_for_approval` | Permission dialog is shown, waiting for user |
| `waiting_for_elicitation` | Elicitation dialog shown, waiting for user input |
| `waiting_for_response` | Claude finished, waiting for user response |
| `waiting_for_clarification` | Claude needs more information from user |
| `waiting_for_input` | Generic waiting for user input |
| `idle` | Session is idle |
| `ended` | Session has ended |
| `disconnected` | Session disconnected (tmux pane closed) |

## Shell Completion

Generate and install shell completion scripts:

### Bash

```bash
claude-tracker completion bash > /etc/bash_completion.d/claude-tracker
# Or for user installation:
claude-tracker completion bash >> ~/.bashrc
```

### Zsh

```bash
claude-tracker completion zsh > "${fpath[1]}/_claude-tracker"
# Or add to ~/.zshrc:
eval "$(claude-tracker completion zsh)"
```

### Fish

```bash
claude-tracker completion fish > ~/.config/fish/completions/claude-tracker.fish
```

## Commands

| Command | Description |
|---------|-------------|
| `daemon` | Start the tracker daemon |
| `status` | Check daemon status |
| `list` | List all tracked sessions |
| `version` | Show version information |
| `completion` | Generate shell completion script |

### Daemon Options

```bash
claude-tracker daemon [options]

Options:
  --socket PATH        Unix socket path (default: ~/.claude-tracker/claude-tracker.sock)
  --cleanup-delay DUR  Time to keep ended sessions (default: 5m)
```

### List Options

```bash
claude-tracker list [options]

Options:
  --socket PATH  Unix socket path
  --json         Output as JSON
```

## Documentation

- [API Reference](docs/API.md) - HTTP API documentation
- [Hooks Guide](docs/HOOKS.md) - Claude Code hooks configuration

## License

MIT
