# API Reference

The claude-tracker daemon exposes an HTTP API over a Unix socket.

## Socket Location

Default: `~/.claude-tracker/claude-tracker.sock`

The socket path can be customized with the `--socket` flag when starting the daemon.

## Making Requests

Use `curl` with the `--unix-socket` option:

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions
```

Or use any HTTP client that supports Unix sockets.

## Endpoints

### GET /sessions

List all tracked sessions.

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `active` | boolean | If `true`, only return active (non-ended) sessions |

**Example Request:**

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions
```

**Example Response:**

```json
[
  {
    "id": "abc123",
    "mode": "hooks_only",
    "tmux_pane": "%5",
    "pid": 12345,
    "working_dir": "/home/user/project",
    "project_name": "project",
    "started_at": "2025-01-08T10:30:00Z",
    "state": "thinking",
    "state_updated_at": "2025-01-08T10:35:00Z"
  }
]
```

### POST /sessions

Create a new session.

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | Yes | Unique session identifier |
| `mode` | string | No | Tracking mode: `tmux`, `hooks_only`, or `recovered` |
| `tmux_pane` | string | No | Tmux pane identifier (e.g., `%5`) |
| `pid` | integer | No | Process ID |
| `working_dir` | string | No | Working directory path |
| `project_name` | string | No | Project name |

**Example Request:**

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock \
  -X POST \
  -H "Content-Type: application/json" \
  -d '{"id": "sess_123", "mode": "hooks_only", "working_dir": "/home/user/project", "project_name": "project"}' \
  http://localhost/sessions
```

**Example Response:**

```json
{
  "id": "sess_123",
  "mode": "hooks_only",
  "pid": 0,
  "working_dir": "/home/user/project",
  "project_name": "project",
  "started_at": "2025-01-08T10:30:00Z",
  "state": "thinking",
  "state_updated_at": "2025-01-08T10:30:00Z"
}
```

**Status Codes:**

| Code | Description |
|------|-------------|
| 201 | Session created |
| 400 | Invalid request (missing id or invalid body) |
| 409 | Session already exists |

### GET /sessions/:id

Get a single session by ID.

**Example Request:**

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions/sess_123
```

**Example Response:**

```json
{
  "id": "sess_123",
  "mode": "hooks_only",
  "pid": 12345,
  "working_dir": "/home/user/project",
  "project_name": "project",
  "started_at": "2025-01-08T10:30:00Z",
  "state": "thinking",
  "state_updated_at": "2025-01-08T10:35:00Z"
}
```

**Status Codes:**

| Code | Description |
|------|-------------|
| 200 | Success |
| 404 | Session not found |

### PATCH /sessions/:id

Update a session's state.

**Request Body:**

| Field | Type | Description |
|-------|------|-------------|
| `state` | string | New state (see Session States) |
| `end` | boolean | If `true`, mark session as ended |

**Example Request - Update State:**

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock \
  -X PATCH \
  -H "Content-Type: application/json" \
  -d '{"state": "waiting_for_approval"}' \
  http://localhost/sessions/sess_123
```

**Example Request - End Session:**

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock \
  -X PATCH \
  -H "Content-Type: application/json" \
  -d '{"end": true}' \
  http://localhost/sessions/sess_123
```

**Example Response:**

```json
{
  "id": "sess_123",
  "mode": "hooks_only",
  "pid": 12345,
  "working_dir": "/home/user/project",
  "project_name": "project",
  "started_at": "2025-01-08T10:30:00Z",
  "state": "waiting_for_approval",
  "state_updated_at": "2025-01-08T10:40:00Z"
}
```

**Status Codes:**

| Code | Description |
|------|-------------|
| 200 | Success |
| 400 | Invalid request (invalid state) |
| 404 | Session not found |

### DELETE /sessions/:id

Delete a session.

**Example Request:**

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock \
  -X DELETE \
  http://localhost/sessions/sess_123
```

**Status Codes:**

| Code | Description |
|------|-------------|
| 204 | Session deleted (no content) |
| 404 | Session not found |

### GET /help

Get API documentation.

**Example Request:**

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/help
```

**Example Response:**

```json
{
  "name": "claude-tracker daemon API",
  "version": "1.0.0",
  "endpoints": [
    {"method": "GET", "path": "/sessions", "description": "List all sessions"},
    {"method": "POST", "path": "/sessions", "description": "Create a new session"},
    {"method": "GET", "path": "/sessions/:id", "description": "Get a session by ID"},
    {"method": "PATCH", "path": "/sessions/:id", "description": "Update a session"},
    {"method": "DELETE", "path": "/sessions/:id", "description": "Delete a session"},
    {"method": "GET", "path": "/help", "description": "Show this help"},
    {"method": "GET", "path": "/openapi.json", "description": "OpenAPI specification"}
  ]
}
```

### GET /openapi.json

Get the OpenAPI specification for the API.

**Example Request:**

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/openapi.json
```

**Example Response:**

```json
{
  "openapi": "3.0.0",
  "info": {
    "title": "claude-tracker daemon API",
    "version": "1.0.0"
  },
  "paths": {
    "/sessions": {
      "get": {
        "summary": "List all sessions",
        "responses": {
          "200": {"description": "List of sessions"}
        }
      },
      "post": {
        "summary": "Create a new session",
        "responses": {
          "201": {"description": "Session created"},
          "400": {"description": "Invalid request"},
          "409": {"description": "Session already exists"}
        }
      }
    }
  }
}
```

## Session Object

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique session identifier |
| `mode` | string | Tracking mode: `tmux`, `hooks_only`, or `recovered` |
| `tmux_pane` | string | Tmux pane identifier (optional) |
| `pid` | integer | Process ID |
| `working_dir` | string | Working directory path |
| `project_name` | string | Project name |
| `started_at` | string | ISO 8601 timestamp when session started |
| `state` | string | Current session state |
| `state_updated_at` | string | ISO 8601 timestamp of last state update |
| `ended_at` | string | ISO 8601 timestamp when session ended (optional) |

## Session States

| State | Description |
|-------|-------------|
| `unknown` | Initial state before first update |
| `thinking` | Claude is processing/generating a response |
| `tool_running` | A tool is currently executing |
| `waiting_for_approval` | Permission dialog is shown |
| `waiting_for_elicitation` | Elicitation dialog shown |
| `waiting_for_response` | Claude finished, waiting for user |
| `waiting_for_clarification` | Claude needs more information |
| `waiting_for_input` | Generic waiting for user input |
| `idle` | Session is idle |
| `ended` | Session has ended |
| `disconnected` | Session disconnected |

## Tracking Modes

| Mode | Description |
|------|-------------|
| `tmux` | Session discovered via tmux pane monitoring |
| `hooks_only` | Session registered via hooks only |
| `recovered` | Session recovered after daemon restart |
