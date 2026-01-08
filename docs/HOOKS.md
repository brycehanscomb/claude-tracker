# Hooks Guide

claude-tracker integrates with Claude Code via its hooks system to track session state in real-time.

## Configuration

Add the following to your Claude Code settings file at `~/.claude/settings.json`:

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

> **Note:** The `matcher` field specifies which events trigger the hook. Use `"*"` to match all events, or a specific tool name like `"Bash"` to filter.

## Hook Commands

| Command | Hook Event | State Transition |
|---------|------------|------------------|
| `register` | SessionStart | Creates new session with `thinking` state |
| `end` | SessionEnd | Sets state to `ended` |
| `stop` | Stop | Sets state to `waiting_for_response` |
| `tool-start` | PreToolUse | Sets state to `tool_running` |
| `tool-end` | PostToolUse | Sets state to `thinking` |
| `permission-request` | PermissionRequest | Sets state to `waiting_for_approval` |
| `notification` | Notification | Sets state based on notification type |
| `user-prompt` | UserPromptSubmit | Sets state to `thinking` |
| `pre-compact` | PreCompact | Sets state to `thinking` |
| `subagent-stop` | SubagentStop | Sets state to `waiting_for_response` |

## Environment Variables

Claude Code sets these environment variables when executing hooks:

| Variable | Description |
|----------|-------------|
| `CLAUDE_SESSION_ID` | Unique identifier for the Claude session |
| `CLAUDE_PROJECT_DIR` | Working directory of the Claude session |
| `TMUX_PANE` | Tmux pane identifier (if running in tmux) |
| `PPID` | Parent process ID |

### claude-tracker Environment Variables

| Variable | Description |
|----------|-------------|
| `CLAUDE_TRACKER_SOCKET` | Override the default socket path |
| `CLAUDE_TRACKER_DEBUG` | Enable debug output (any non-empty value) |

## Custom Socket Location

To use a custom socket location, set the `CLAUDE_TRACKER_SOCKET` environment variable:

```bash
export CLAUDE_TRACKER_SOCKET=/tmp/my-tracker.sock
```

Then start the daemon with the matching socket path:

```bash
claude-tracker daemon --socket /tmp/my-tracker.sock
```

## Debugging

### Enable Debug Output

Set `CLAUDE_TRACKER_DEBUG` to see error messages from hook commands:

```bash
export CLAUDE_TRACKER_DEBUG=1
```

By default, hook commands exit silently on errors to avoid blocking Claude Code.

### Check Daemon Status

```bash
claude-tracker status
```

### View Session States

```bash
# Table format
claude-tracker list

# JSON format
claude-tracker list --json
```

### Query API Directly

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions | jq
```

### Check Socket Permissions

The socket is created with `0600` permissions (owner read/write only):

```bash
ls -la ~/.claude-tracker/claude-tracker.sock
```

## State Transitions

The following diagram shows typical state transitions:

```
SessionStart
     |
     v
 [thinking] <------ UserPromptSubmit
     |              PreCompact
     |
     +---> PreToolUse ---> [tool_running]
     |                           |
     |                     PostToolUse
     |                           |
     +<--------------------------+
     |
     +---> PermissionRequest ---> [waiting_for_approval]
     |                                    |
     |                              (user approves)
     |                                    |
     +<-----------------------------------+
     |
     +---> Stop ---> [waiting_for_response]
     |
     +---> Notification (idle_prompt) ---> [idle]
     |
     +---> Notification (elicitation_dialog) ---> [waiting_for_elicitation]
     |
     +---> SessionEnd ---> [ended]
```

## Troubleshooting

### Hook commands not working

1. Verify the daemon is running:
   ```bash
   claude-tracker status
   ```

2. Enable debug mode:
   ```bash
   export CLAUDE_TRACKER_DEBUG=1
   ```

3. Check that `claude-tracker` is in your PATH:
   ```bash
   which claude-tracker
   ```

### Socket connection refused

1. Ensure the daemon is running
2. Check the socket path matches between daemon and hooks
3. Verify socket file exists and has correct permissions

### Sessions not appearing

1. Verify hooks are configured in `~/.claude/settings.json`
2. Check that `CLAUDE_SESSION_ID` is being set by Claude Code
3. Try registering a session manually:
   ```bash
   CLAUDE_SESSION_ID=test-123 claude-tracker register
   ```
