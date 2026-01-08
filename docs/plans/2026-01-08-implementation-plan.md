# Claude Tracker Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go daemon that tracks Claude Code session state via hooks and tmux pane inspection, exposing data through a Unix socket HTTP API.

**Architecture:** Single binary with subcommands - `daemon` runs the server, hook commands (`register`, `stop`, etc.) are lightweight clients that send updates. Session state stored in-memory with polling for tmux pane inspection.

**Tech Stack:** Go 1.21+, stdlib only (net/http for API, encoding/json, os/exec for tmux)

---

## Task 1: Project Setup

**Files:**
- Create: `go.mod`
- Create: `cmd/claude-tracker/main.go`

**Step 1: Initialize Go module**

```bash
cd /Users/bryce/Dev/claude-tracker
go mod init github.com/brycehanscomb/claude-tracker
```

**Step 2: Create minimal main.go**

```go
// cmd/claude-tracker/main.go
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("claude-tracker: track Claude Code sessions")
		fmt.Println("\nUsage: claude-tracker <command>")
		fmt.Println("\nCommands:")
		fmt.Println("  daemon     Start the tracker daemon")
		fmt.Println("  status     Check daemon status")
		fmt.Println("  --help     Show this help")
		os.Exit(0)
	}

	switch os.Args[1] {
	case "--help", "-h":
		fmt.Println("claude-tracker: track Claude Code sessions")
		fmt.Println("\nUsage: claude-tracker <command>")
		fmt.Println("\nCommands:")
		fmt.Println("  daemon     Start the tracker daemon")
		fmt.Println("  status     Check daemon status")
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
```

**Step 3: Verify it builds**

Run: `go build -o claude-tracker ./cmd/claude-tracker`
Expected: Binary created, no errors

**Step 4: Test help output**

Run: `./claude-tracker --help`
Expected: Shows usage text

**Step 5: Commit**

```bash
git add go.mod cmd/
git commit -m "feat: initial project setup with CLI skeleton"
```

---

## Task 2: Session State Types

**Files:**
- Create: `internal/session/state.go`
- Create: `internal/session/state_test.go`

**Step 1: Write state type tests**

```go
// internal/session/state_test.go
package session

import (
	"encoding/json"
	"testing"
)

func TestStateString(t *testing.T) {
	tests := []struct {
		state State
		want  string
	}{
		{StateThinking, "thinking"},
		{StateToolRunning, "tool_running"},
		{StateWaitingForApproval, "waiting_for_approval"},
		{StateWaitingForElicitation, "waiting_for_elicitation"},
		{StateWaitingForResponse, "waiting_for_response"},
		{StateWaitingForClarification, "waiting_for_clarification"},
		{StateWaitingForInput, "waiting_for_input"},
		{StateIdle, "idle"},
		{StateEnded, "ended"},
		{StateDisconnected, "disconnected"},
	}

	for _, tt := range tests {
		if got := tt.state.String(); got != tt.want {
			t.Errorf("State(%d).String() = %q, want %q", tt.state, got, tt.want)
		}
	}
}

func TestStateJSON(t *testing.T) {
	s := StateThinking
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `"thinking"` {
		t.Errorf("got %s, want %q", data, "thinking")
	}

	var decoded State
	if err := json.Unmarshal([]byte(`"tool_running"`), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != StateToolRunning {
		t.Errorf("got %v, want %v", decoded, StateToolRunning)
	}
}

func TestModeString(t *testing.T) {
	if ModeTmux.String() != "tmux" {
		t.Errorf("got %q, want %q", ModeTmux.String(), "tmux")
	}
	if ModeHooksOnly.String() != "hooks_only" {
		t.Errorf("got %q, want %q", ModeHooksOnly.String(), "hooks_only")
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test ./internal/session/... -v`
Expected: FAIL (package doesn't exist)

**Step 3: Implement state types**

```go
// internal/session/state.go
package session

import (
	"encoding/json"
	"fmt"
)

// State represents the current activity state of a Claude Code session.
type State int

const (
	StateUnknown State = iota
	StateThinking
	StateToolRunning
	StateWaitingForApproval
	StateWaitingForElicitation
	StateWaitingForResponse
	StateWaitingForClarification
	StateWaitingForInput
	StateIdle
	StateEnded
	StateDisconnected
)

var stateNames = map[State]string{
	StateUnknown:                 "unknown",
	StateThinking:                "thinking",
	StateToolRunning:             "tool_running",
	StateWaitingForApproval:      "waiting_for_approval",
	StateWaitingForElicitation:   "waiting_for_elicitation",
	StateWaitingForResponse:      "waiting_for_response",
	StateWaitingForClarification: "waiting_for_clarification",
	StateWaitingForInput:         "waiting_for_input",
	StateIdle:                    "idle",
	StateEnded:                   "ended",
	StateDisconnected:            "disconnected",
}

var nameToState = map[string]State{}

func init() {
	for s, name := range stateNames {
		nameToState[name] = s
	}
}

func (s State) String() string {
	if name, ok := stateNames[s]; ok {
		return name
	}
	return fmt.Sprintf("State(%d)", s)
}

func (s State) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s *State) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if state, ok := nameToState[name]; ok {
		*s = state
		return nil
	}
	return fmt.Errorf("unknown state: %s", name)
}

// Mode represents how the session is being tracked.
type Mode int

const (
	ModeTmux Mode = iota
	ModeHooksOnly
	ModeRecovered
)

var modeNames = map[Mode]string{
	ModeTmux:      "tmux",
	ModeHooksOnly: "hooks_only",
	ModeRecovered: "recovered",
}

var nameToMode = map[string]Mode{}

func init() {
	for m, name := range modeNames {
		nameToMode[name] = m
	}
}

func (m Mode) String() string {
	if name, ok := modeNames[m]; ok {
		return name
	}
	return fmt.Sprintf("Mode(%d)", m)
}

func (m Mode) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *Mode) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	if mode, ok := nameToMode[name]; ok {
		*m = mode
		return nil
	}
	return fmt.Errorf("unknown mode: %s", name)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/session/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/session/
git commit -m "feat: add session state and mode types"
```

---

## Task 3: Session Struct

**Files:**
- Create: `internal/session/session.go`
- Create: `internal/session/session_test.go`

**Step 1: Write session struct tests**

```go
// internal/session/session_test.go
package session

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSessionJSON(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	s := &Session{
		ID:             "sess_abc123",
		Mode:           ModeTmux,
		TmuxPane:       "%5",
		PID:            12345,
		WorkingDir:     "/home/user/project",
		ProjectName:    "project",
		StartedAt:      now,
		State:          StateThinking,
		StateUpdatedAt: now,
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}

	var decoded Session
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	if decoded.ID != s.ID {
		t.Errorf("ID: got %q, want %q", decoded.ID, s.ID)
	}
	if decoded.Mode != s.Mode {
		t.Errorf("Mode: got %v, want %v", decoded.Mode, s.Mode)
	}
	if decoded.State != s.State {
		t.Errorf("State: got %v, want %v", decoded.State, s.State)
	}
}

func TestSessionSetState(t *testing.T) {
	s := &Session{
		State:          StateThinking,
		StateUpdatedAt: time.Now().Add(-time.Minute),
	}

	before := s.StateUpdatedAt
	s.SetState(StateToolRunning)

	if s.State != StateToolRunning {
		t.Errorf("State: got %v, want %v", s.State, StateToolRunning)
	}
	if !s.StateUpdatedAt.After(before) {
		t.Error("StateUpdatedAt should be updated")
	}
}

func TestNewSession(t *testing.T) {
	s := NewSession("sess_123", ModeTmux, "%5", 12345, "/home/user", "myproject")

	if s.ID != "sess_123" {
		t.Errorf("ID: got %q, want %q", s.ID, "sess_123")
	}
	if s.State != StateThinking {
		t.Errorf("initial state should be thinking, got %v", s.State)
	}
	if s.StartedAt.IsZero() {
		t.Error("StartedAt should be set")
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test ./internal/session/... -v`
Expected: FAIL (Session type not found)

**Step 3: Implement session struct**

```go
// internal/session/session.go
package session

import (
	"time"
)

// Session represents a Claude Code session being tracked.
type Session struct {
	ID             string     `json:"id"`
	Mode           Mode       `json:"mode"`
	TmuxPane       string     `json:"tmux_pane,omitempty"`
	PID            int        `json:"pid"`
	WorkingDir     string     `json:"working_dir"`
	ProjectName    string     `json:"project_name"`
	StartedAt      time.Time  `json:"started_at"`
	State          State      `json:"state"`
	StateUpdatedAt time.Time  `json:"state_updated_at"`
	EndedAt        *time.Time `json:"ended_at,omitempty"`
}

// NewSession creates a new session with sensible defaults.
func NewSession(id string, mode Mode, tmuxPane string, pid int, workingDir, projectName string) *Session {
	now := time.Now()
	return &Session{
		ID:             id,
		Mode:           mode,
		TmuxPane:       tmuxPane,
		PID:            pid,
		WorkingDir:     workingDir,
		ProjectName:    projectName,
		StartedAt:      now,
		State:          StateThinking,
		StateUpdatedAt: now,
	}
}

// SetState updates the session state and timestamp.
func (s *Session) SetState(state State) {
	s.State = state
	s.StateUpdatedAt = time.Now()
}

// End marks the session as ended.
func (s *Session) End() {
	now := time.Now()
	s.EndedAt = &now
	s.SetState(StateEnded)
}

// IsEnded returns true if the session has ended.
func (s *Session) IsEnded() bool {
	return s.EndedAt != nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/session/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/session/
git commit -m "feat: add Session struct with state management"
```

---

## Task 4: Session Registry

**Files:**
- Create: `internal/session/registry.go`
- Create: `internal/session/registry_test.go`

**Step 1: Write registry tests**

```go
// internal/session/registry_test.go
package session

import (
	"testing"
	"time"
)

func TestRegistryAddGet(t *testing.T) {
	r := NewRegistry()
	s := NewSession("sess_1", ModeTmux, "%1", 123, "/home", "proj")

	r.Add(s)

	got, ok := r.Get("sess_1")
	if !ok {
		t.Fatal("session not found")
	}
	if got.ID != "sess_1" {
		t.Errorf("got %q, want %q", got.ID, "sess_1")
	}
}

func TestRegistryList(t *testing.T) {
	r := NewRegistry()
	r.Add(NewSession("sess_1", ModeTmux, "%1", 123, "/home", "proj1"))
	r.Add(NewSession("sess_2", ModeTmux, "%2", 124, "/home", "proj2"))

	list := r.List()
	if len(list) != 2 {
		t.Errorf("got %d sessions, want 2", len(list))
	}
}

func TestRegistryRemove(t *testing.T) {
	r := NewRegistry()
	r.Add(NewSession("sess_1", ModeTmux, "%1", 123, "/home", "proj"))

	r.Remove("sess_1")

	_, ok := r.Get("sess_1")
	if ok {
		t.Error("session should be removed")
	}
}

func TestRegistryActiveOnly(t *testing.T) {
	r := NewRegistry()
	s1 := NewSession("sess_1", ModeTmux, "%1", 123, "/home", "proj1")
	s2 := NewSession("sess_2", ModeTmux, "%2", 124, "/home", "proj2")
	s2.End()

	r.Add(s1)
	r.Add(s2)

	active := r.ListActive()
	if len(active) != 1 {
		t.Errorf("got %d active, want 1", len(active))
	}
	if active[0].ID != "sess_1" {
		t.Errorf("got %q, want sess_1", active[0].ID)
	}
}

func TestRegistryCleanup(t *testing.T) {
	r := NewRegistry()
	s := NewSession("sess_1", ModeTmux, "%1", 123, "/home", "proj")
	s.End()
	// Backdate the end time
	past := time.Now().Add(-10 * time.Minute)
	s.EndedAt = &past

	r.Add(s)

	removed := r.Cleanup(5 * time.Minute)
	if removed != 1 {
		t.Errorf("got %d removed, want 1", removed)
	}

	_, ok := r.Get("sess_1")
	if ok {
		t.Error("session should be cleaned up")
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test ./internal/session/... -v -run Registry`
Expected: FAIL (Registry not found)

**Step 3: Implement registry**

```go
// internal/session/registry.go
package session

import (
	"sync"
	"time"
)

// Registry holds all tracked sessions.
type Registry struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

// NewRegistry creates an empty session registry.
func NewRegistry() *Registry {
	return &Registry{
		sessions: make(map[string]*Session),
	}
}

// Add registers a new session.
func (r *Registry) Add(s *Session) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[s.ID] = s
}

// Get retrieves a session by ID.
func (r *Registry) Get(id string) (*Session, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sessions[id]
	return s, ok
}

// Remove deletes a session from the registry.
func (r *Registry) Remove(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, id)
}

// List returns all sessions.
func (r *Registry) List() []*Session {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*Session, 0, len(r.sessions))
	for _, s := range r.sessions {
		result = append(result, s)
	}
	return result
}

// ListActive returns only non-ended sessions.
func (r *Registry) ListActive() []*Session {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*Session, 0)
	for _, s := range r.sessions {
		if !s.IsEnded() {
			result = append(result, s)
		}
	}
	return result
}

// Update applies a function to a session if it exists.
func (r *Registry) Update(id string, fn func(*Session)) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.sessions[id]; ok {
		fn(s)
		return true
	}
	return false
}

// Cleanup removes sessions that ended more than maxAge ago.
// Returns the number of sessions removed.
func (r *Registry) Cleanup(maxAge time.Duration) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	removed := 0

	for id, s := range r.sessions {
		if s.EndedAt != nil && s.EndedAt.Before(cutoff) {
			delete(r.sessions, id)
			removed++
		}
	}
	return removed
}

// Count returns total session count.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.sessions)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/session/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/session/
git commit -m "feat: add thread-safe session registry"
```

---

## Task 5: Unix Socket HTTP Server

**Files:**
- Create: `internal/daemon/server.go`
- Create: `internal/daemon/server_test.go`

**Step 1: Write server tests**

```go
// internal/daemon/server_test.go
package daemon

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/session"
)

func TestServerStartStop(t *testing.T) {
	tmpDir := t.TempDir()
	socketPath := filepath.Join(tmpDir, "test.sock")

	reg := session.NewRegistry()
	srv := NewServer(socketPath, reg)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start()
	}()

	// Wait for server to start
	time.Sleep(100 * time.Millisecond)

	// Check socket exists
	if _, err := os.Stat(socketPath); os.IsNotExist(err) {
		t.Fatal("socket file not created")
	}

	// Stop server
	if err := srv.Stop(); err != nil {
		t.Fatalf("stop error: %v", err)
	}
}

func TestServerListSessions(t *testing.T) {
	tmpDir := t.TempDir()
	socketPath := filepath.Join(tmpDir, "test.sock")

	reg := session.NewRegistry()
	reg.Add(session.NewSession("sess_1", session.ModeTmux, "%1", 123, "/home", "proj"))

	srv := NewServer(socketPath, reg)

	go srv.Start()
	defer srv.Stop()
	time.Sleep(100 * time.Millisecond)

	// Make request via Unix socket
	client := &http.Client{
		Transport: &http.Transport{
			Dial: func(_, _ string) (net.Conn, error) {
				return net.Dial("unix", socketPath)
			},
		},
	}

	resp, err := client.Get("http://localhost/sessions")
	if err != nil {
		t.Fatalf("request error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status: got %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var sessions []*session.Session
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		t.Fatalf("decode error: %v", err)
	}

	if len(sessions) != 1 {
		t.Errorf("got %d sessions, want 1", len(sessions))
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test ./internal/daemon/... -v`
Expected: FAIL (package doesn't exist)

**Step 3: Implement server**

```go
// internal/daemon/server.go
package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/session"
)

// Server handles HTTP requests over a Unix socket.
type Server struct {
	socketPath string
	registry   *session.Registry
	listener   net.Listener
	httpServer *http.Server
}

// NewServer creates a new Unix socket HTTP server.
func NewServer(socketPath string, registry *session.Registry) *Server {
	s := &Server{
		socketPath: socketPath,
		registry:   registry,
	}
	s.httpServer = &http.Server{
		Handler: s.routes(),
	}
	return s
}

// Start begins listening on the Unix socket.
func (s *Server) Start() error {
	// Remove existing socket file
	if err := os.RemoveAll(s.socketPath); err != nil {
		return fmt.Errorf("remove socket: %w", err)
	}

	listener, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	s.listener = listener

	// Set socket permissions (owner only)
	if err := os.Chmod(s.socketPath, 0600); err != nil {
		listener.Close()
		return fmt.Errorf("chmod: %w", err)
	}

	return s.httpServer.Serve(listener)
}

// Stop gracefully shuts down the server.
func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(ctx)
}

// SocketPath returns the path to the Unix socket.
func (s *Server) SocketPath() string {
	return s.socketPath
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/sessions", s.handleSessions)
	mux.HandleFunc("/sessions/", s.handleSession)
	mux.HandleFunc("/help", s.handleHelp)
	mux.HandleFunc("/openapi.json", s.handleOpenAPI)

	return mux
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listSessions(w, r)
	case http.MethodPost:
		s.createSession(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/sessions/")
	if id == "" {
		http.Error(w, "session ID required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.getSession(w, r, id)
	case http.MethodPatch:
		s.updateSession(w, r, id)
	case http.MethodDelete:
		s.deleteSession(w, r, id)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) listSessions(w http.ResponseWriter, r *http.Request) {
	sessions := s.registry.List()
	writeJSON(w, sessions)
}

func (s *Server) getSession(w http.ResponseWriter, r *http.Request, id string) {
	sess, ok := s.registry.Get(id)
	if !ok {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}
	writeJSON(w, sess)
}

func (s *Server) createSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          string `json:"id"`
		TmuxPane    string `json:"tmux_pane"`
		PID         int    `json:"pid"`
		WorkingDir  string `json:"working_dir"`
		ProjectName string `json:"project_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	mode := session.ModeHooksOnly
	if req.TmuxPane != "" {
		mode = session.ModeTmux
	}

	sess := session.NewSession(req.ID, mode, req.TmuxPane, req.PID, req.WorkingDir, req.ProjectName)
	s.registry.Add(sess)

	w.WriteHeader(http.StatusCreated)
	writeJSON(w, sess)
}

func (s *Server) updateSession(w http.ResponseWriter, r *http.Request, id string) {
	var req struct {
		State string `json:"state"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	var newState session.State
	if err := json.Unmarshal([]byte(`"`+req.State+`"`), &newState); err != nil {
		http.Error(w, "invalid state: "+req.State, http.StatusBadRequest)
		return
	}

	ok := s.registry.Update(id, func(sess *session.Session) {
		sess.SetState(newState)
	})

	if !ok {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}

	sess, _ := s.registry.Get(id)
	writeJSON(w, sess)
}

func (s *Server) deleteSession(w http.ResponseWriter, r *http.Request, id string) {
	ok := s.registry.Update(id, func(sess *session.Session) {
		sess.End()
	})

	if !ok {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}

	sess, _ := s.registry.Get(id)
	writeJSON(w, sess)
}

func (s *Server) handleHelp(w http.ResponseWriter, r *http.Request) {
	help := `claude-tracker API

Endpoints:
  GET    /sessions      List all sessions
  POST   /sessions      Register a new session
  GET    /sessions/:id  Get a specific session
  PATCH  /sessions/:id  Update session state
  DELETE /sessions/:id  Mark session as ended
  GET    /help          This help text
  GET    /openapi.json  OpenAPI specification
`
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(help))
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	spec := map[string]interface{}{
		"openapi": "3.0.0",
		"info": map[string]string{
			"title":   "claude-tracker API",
			"version": "1.0.0",
		},
		"paths": map[string]interface{}{
			"/sessions": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "List all sessions",
					"operationId": "listSessions",
				},
				"post": map[string]interface{}{
					"summary":     "Register a new session",
					"operationId": "createSession",
				},
			},
			"/sessions/{id}": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "Get a session by ID",
					"operationId": "getSession",
				},
				"patch": map[string]interface{}{
					"summary":     "Update session state",
					"operationId": "updateSession",
				},
				"delete": map[string]interface{}{
					"summary":     "Mark session as ended",
					"operationId": "deleteSession",
				},
			},
		},
	}
	writeJSON(w, spec)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/daemon/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/daemon/
git commit -m "feat: add Unix socket HTTP server with session CRUD"
```

---

## Task 6: Daemon Command

**Files:**
- Create: `internal/daemon/daemon.go`
- Modify: `cmd/claude-tracker/main.go`

**Step 1: Create daemon manager**

```go
// internal/daemon/daemon.go
package daemon

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/session"
)

// Config holds daemon configuration.
type Config struct {
	SocketPath   string
	CleanupDelay time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	home, _ := os.UserHomeDir()
	return Config{
		SocketPath:   filepath.Join(home, ".claude-tracker", "claude-tracker.sock"),
		CleanupDelay: 5 * time.Minute,
	}
}

// Daemon manages the tracker daemon lifecycle.
type Daemon struct {
	config   Config
	registry *session.Registry
	server   *Server
	stopCh   chan struct{}
}

// New creates a new daemon instance.
func New(config Config) *Daemon {
	return &Daemon{
		config:   config,
		registry: session.NewRegistry(),
		stopCh:   make(chan struct{}),
	}
}

// Run starts the daemon and blocks until stopped.
func (d *Daemon) Run() error {
	// Ensure socket directory exists
	socketDir := filepath.Dir(d.config.SocketPath)
	if err := os.MkdirAll(socketDir, 0700); err != nil {
		return fmt.Errorf("create socket dir: %w", err)
	}

	// Create server
	d.server = NewServer(d.config.SocketPath, d.registry)

	// Start cleanup goroutine
	go d.cleanupLoop()

	// Handle signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\nShutting down...")
		d.Stop()
	}()

	fmt.Printf("claude-tracker daemon started\n")
	fmt.Printf("Socket: %s\n", d.config.SocketPath)

	// Start server (blocks)
	err := d.server.Start()
	if err != nil && err.Error() != "http: Server closed" {
		return err
	}
	return nil
}

// Stop gracefully stops the daemon.
func (d *Daemon) Stop() error {
	close(d.stopCh)
	if d.server != nil {
		return d.server.Stop()
	}
	return nil
}

func (d *Daemon) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			removed := d.registry.Cleanup(d.config.CleanupDelay)
			if removed > 0 {
				fmt.Printf("Cleaned up %d ended session(s)\n", removed)
			}
		case <-d.stopCh:
			return
		}
	}
}
```

**Step 2: Update main.go to add daemon command**

```go
// cmd/claude-tracker/main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/daemon"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "daemon":
		runDaemon(os.Args[2:])
	case "status":
		runStatus(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Printf("claude-tracker %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		fmt.Fprintf(os.Stderr, "Run 'claude-tracker --help' for usage.\n")
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`claude-tracker - Track Claude Code sessions

Usage: claude-tracker <command> [options]

Commands:
  daemon      Start the tracker daemon
  status      Check daemon status and list sessions
  version     Show version information

Hook Commands (called by Claude Code hooks):
  register             Register a new session
  end                  Mark session as ended
  stop                 Claude finished responding
  tool-start           Tool execution started
  tool-end             Tool execution ended
  permission-request   Permission dialog shown
  notification         Handle notification
  user-prompt          User submitted a prompt
  pre-compact          Context compaction starting
  subagent-stop        Subagent finished

Run 'claude-tracker <command> --help' for command-specific help.`)
}

func runDaemon(args []string) {
	fs := flag.NewFlagSet("daemon", flag.ExitOnError)
	config := daemon.DefaultConfig()

	fs.StringVar(&config.SocketPath, "socket", config.SocketPath, "Unix socket path")
	fs.DurationVar(&config.CleanupDelay, "cleanup-delay", config.CleanupDelay, "Time to keep ended sessions")

	fs.Usage = func() {
		fmt.Println(`Start the tracker daemon

Usage: claude-tracker daemon [options]

Options:`)
		fs.PrintDefaults()
	}

	fs.Parse(args)

	d := daemon.New(config)
	if err := d.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "daemon error: %v\n", err)
		os.Exit(1)
	}
}

func runStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	config := daemon.DefaultConfig()

	fs.StringVar(&config.SocketPath, "socket", config.SocketPath, "Unix socket path")
	jsonOutput := fs.Bool("json", false, "Output as JSON")

	fs.Usage = func() {
		fmt.Println(`Check daemon status and list sessions

Usage: claude-tracker status [options]

Options:`)
		fs.PrintDefaults()
	}

	fs.Parse(args)

	// Check if socket exists
	if _, err := os.Stat(config.SocketPath); os.IsNotExist(err) {
		if *jsonOutput {
			fmt.Println(`{"running": false}`)
		} else {
			fmt.Println("Daemon is not running")
		}
		os.Exit(1)
	}

	if *jsonOutput {
		fmt.Println(`{"running": true, "socket": "` + config.SocketPath + `"}`)
	} else {
		fmt.Println("Daemon is running")
		fmt.Printf("Socket: %s\n", config.SocketPath)
	}
}
```

**Step 3: Build and test daemon**

Run: `go build -o claude-tracker ./cmd/claude-tracker && ./claude-tracker --help`
Expected: Shows usage with daemon command

**Step 4: Commit**

```bash
git add cmd/ internal/daemon/
git commit -m "feat: add daemon command with lifecycle management"
```

---

## Task 7: Hook Client Commands

**Files:**
- Create: `internal/client/client.go`
- Create: `internal/hooks/hooks.go`
- Modify: `cmd/claude-tracker/main.go`

**Step 1: Create HTTP client for Unix socket**

```go
// internal/client/client.go
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
)

// Client communicates with the daemon via Unix socket.
type Client struct {
	socketPath string
	httpClient *http.Client
}

// New creates a new client.
func New(socketPath string) *Client {
	return &Client{
		socketPath: socketPath,
		httpClient: &http.Client{
			Transport: &http.Transport{
				Dial: func(_, _ string) (net.Conn, error) {
					return net.Dial("unix", socketPath)
				},
			},
		},
	}
}

// RegisterSession registers a new session with the daemon.
func (c *Client) RegisterSession(id, tmuxPane string, pid int, workingDir, projectName string) error {
	body := map[string]interface{}{
		"id":           id,
		"tmux_pane":    tmuxPane,
		"pid":          pid,
		"working_dir":  workingDir,
		"project_name": projectName,
	}
	return c.post("/sessions", body)
}

// UpdateState updates a session's state.
func (c *Client) UpdateState(id, state string) error {
	body := map[string]string{"state": state}
	return c.patch("/sessions/"+id, body)
}

// EndSession marks a session as ended.
func (c *Client) EndSession(id string) error {
	return c.delete("/sessions/" + id)
}

// ListSessions returns all sessions.
func (c *Client) ListSessions() ([]map[string]interface{}, error) {
	resp, err := c.httpClient.Get("http://localhost/sessions")
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var sessions []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	return sessions, nil
}

func (c *Client) post(path string, body interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Post("http://localhost"+path, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server error %d: %s", resp.StatusCode, body)
	}
	return nil
}

func (c *Client) patch(path string, body interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPatch, "http://localhost"+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server error %d: %s", resp.StatusCode, body)
	}
	return nil
}

func (c *Client) delete(path string) error {
	req, err := http.NewRequest(http.MethodDelete, "http://localhost"+path, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server error %d: %s", resp.StatusCode, body)
	}
	return nil
}
```

**Step 2: Create hook command handlers**

```go
// internal/hooks/hooks.go
package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/brycehanscomb/claude-tracker/internal/client"
)

// Handler processes hook events.
type Handler struct {
	client *client.Client
}

// NewHandler creates a hook handler.
func NewHandler(socketPath string) *Handler {
	return &Handler{
		client: client.New(socketPath),
	}
}

// Register handles SessionStart hook.
func (h *Handler) Register() error {
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		sessionID = generateSessionID()
	}

	tmuxPane := os.Getenv("TMUX_PANE")
	pidStr := os.Getenv("PPID")
	pid, _ := strconv.Atoi(pidStr)
	if pid == 0 {
		pid = os.Getppid()
	}

	workingDir := os.Getenv("CLAUDE_PROJECT_DIR")
	if workingDir == "" {
		workingDir, _ = os.Getwd()
	}

	projectName := filepath.Base(workingDir)

	return h.client.RegisterSession(sessionID, tmuxPane, pid, workingDir, projectName)
}

// End handles SessionEnd hook.
func (h *Handler) End() error {
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}
	return h.client.EndSession(sessionID)
}

// Stop handles Stop hook - Claude finished responding.
func (h *Handler) Stop() error {
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}
	// In hooks_only mode, this becomes waiting_for_response
	// In tmux mode, the poller will refine to waiting_for_input or waiting_for_clarification
	return h.client.UpdateState(sessionID, "waiting_for_response")
}

// ToolStart handles PreToolUse hook.
func (h *Handler) ToolStart() error {
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}
	return h.client.UpdateState(sessionID, "tool_running")
}

// ToolEnd handles PostToolUse hook.
func (h *Handler) ToolEnd() error {
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}
	return h.client.UpdateState(sessionID, "thinking")
}

// PermissionRequest handles PermissionRequest hook.
func (h *Handler) PermissionRequest() error {
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}
	return h.client.UpdateState(sessionID, "waiting_for_approval")
}

// Notification handles Notification hook.
func (h *Handler) Notification() error {
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}

	// Read notification data from stdin
	var data struct {
		NotificationType string `json:"notification_type"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&data); err != nil {
		// If we can't read stdin, just ignore
		return nil
	}

	switch data.NotificationType {
	case "idle_prompt":
		return h.client.UpdateState(sessionID, "idle")
	case "elicitation_dialog":
		return h.client.UpdateState(sessionID, "waiting_for_elicitation")
	}
	return nil
}

// UserPrompt handles UserPromptSubmit hook.
func (h *Handler) UserPrompt() error {
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}
	return h.client.UpdateState(sessionID, "thinking")
}

// PreCompact handles PreCompact hook.
func (h *Handler) PreCompact() error {
	// Just update to thinking state during compaction
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}
	return h.client.UpdateState(sessionID, "thinking")
}

// SubagentStop handles SubagentStop hook.
func (h *Handler) SubagentStop() error {
	// For now, treat same as Stop
	return h.Stop()
}

func generateSessionID() string {
	// Simple ID generation - in production might use UUID
	return fmt.Sprintf("sess_%d", os.Getpid())
}
```

**Step 3: Update main.go with hook commands**

```go
// cmd/claude-tracker/main.go
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/client"
	"github.com/brycehanscomb/claude-tracker/internal/daemon"
	"github.com/brycehanscomb/claude-tracker/internal/hooks"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "daemon":
		runDaemon(os.Args[2:])
	case "status":
		runStatus(os.Args[2:])
	case "list":
		runList(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Printf("claude-tracker %s\n", version)

	// Hook commands
	case "register":
		runHookCommand(func(h *hooks.Handler) error { return h.Register() })
	case "end":
		runHookCommand(func(h *hooks.Handler) error { return h.End() })
	case "stop":
		runHookCommand(func(h *hooks.Handler) error { return h.Stop() })
	case "tool-start":
		runHookCommand(func(h *hooks.Handler) error { return h.ToolStart() })
	case "tool-end":
		runHookCommand(func(h *hooks.Handler) error { return h.ToolEnd() })
	case "permission-request":
		runHookCommand(func(h *hooks.Handler) error { return h.PermissionRequest() })
	case "notification":
		runHookCommand(func(h *hooks.Handler) error { return h.Notification() })
	case "user-prompt":
		runHookCommand(func(h *hooks.Handler) error { return h.UserPrompt() })
	case "pre-compact":
		runHookCommand(func(h *hooks.Handler) error { return h.PreCompact() })
	case "subagent-stop":
		runHookCommand(func(h *hooks.Handler) error { return h.SubagentStop() })

	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		fmt.Fprintf(os.Stderr, "Run 'claude-tracker --help' for usage.\n")
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`claude-tracker - Track Claude Code sessions

Usage: claude-tracker <command> [options]

Commands:
  daemon      Start the tracker daemon
  status      Check daemon status
  list        List all sessions
  version     Show version information

Hook Commands (called by Claude Code hooks):
  register             Register a new session (SessionStart)
  end                  Mark session as ended (SessionEnd)
  stop                 Claude finished responding (Stop)
  tool-start           Tool execution started (PreToolUse)
  tool-end             Tool execution ended (PostToolUse)
  permission-request   Permission dialog shown (PermissionRequest)
  notification         Handle notification (Notification)
  user-prompt          User submitted a prompt (UserPromptSubmit)
  pre-compact          Context compaction starting (PreCompact)
  subagent-stop        Subagent finished (SubagentStop)

Run 'claude-tracker <command> --help' for command-specific help.`)
}

func runDaemon(args []string) {
	fs := flag.NewFlagSet("daemon", flag.ExitOnError)
	config := daemon.DefaultConfig()

	fs.StringVar(&config.SocketPath, "socket", config.SocketPath, "Unix socket path")
	fs.DurationVar(&config.CleanupDelay, "cleanup-delay", config.CleanupDelay, "Time to keep ended sessions")

	fs.Usage = func() {
		fmt.Println(`Start the tracker daemon

Usage: claude-tracker daemon [options]

Options:`)
		fs.PrintDefaults()
	}

	fs.Parse(args)

	d := daemon.New(config)
	if err := d.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "daemon error: %v\n", err)
		os.Exit(1)
	}
}

func runStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	config := daemon.DefaultConfig()

	fs.StringVar(&config.SocketPath, "socket", config.SocketPath, "Unix socket path")
	jsonOutput := fs.Bool("json", false, "Output as JSON")

	fs.Usage = func() {
		fmt.Println(`Check daemon status

Usage: claude-tracker status [options]

Options:`)
		fs.PrintDefaults()
	}

	fs.Parse(args)

	// Check if socket exists
	if _, err := os.Stat(config.SocketPath); os.IsNotExist(err) {
		if *jsonOutput {
			fmt.Println(`{"running": false}`)
		} else {
			fmt.Println("Daemon is not running")
		}
		os.Exit(1)
	}

	if *jsonOutput {
		fmt.Println(`{"running": true, "socket": "` + config.SocketPath + `"}`)
	} else {
		fmt.Println("Daemon is running")
		fmt.Printf("Socket: %s\n", config.SocketPath)
	}
}

func runList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	config := daemon.DefaultConfig()

	fs.StringVar(&config.SocketPath, "socket", config.SocketPath, "Unix socket path")
	jsonOutput := fs.Bool("json", false, "Output as JSON")

	fs.Usage = func() {
		fmt.Println(`List all tracked sessions

Usage: claude-tracker list [options]

Options:`)
		fs.PrintDefaults()
	}

	fs.Parse(args)

	c := client.New(config.SocketPath)
	sessions, err := c.ListSessions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if *jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(sessions)
	} else {
		if len(sessions) == 0 {
			fmt.Println("No active sessions")
			return
		}
		for _, s := range sessions {
			fmt.Printf("%-20s %-25s %s\n", s["id"], s["state"], s["project_name"])
		}
	}
}

func runHookCommand(fn func(*hooks.Handler) error) {
	config := daemon.DefaultConfig()

	// Allow socket override via env var
	if sock := os.Getenv("CLAUDE_TRACKER_SOCKET"); sock != "" {
		config.SocketPath = sock
	}

	h := hooks.NewHandler(config.SocketPath)
	if err := fn(h); err != nil {
		// Hooks should fail silently to not disrupt Claude Code
		// But log for debugging
		if os.Getenv("CLAUDE_TRACKER_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "claude-tracker: %v\n", err)
		}
		os.Exit(0) // Exit 0 to not block Claude
	}
}
```

**Step 4: Build and verify**

Run: `go build -o claude-tracker ./cmd/claude-tracker && ./claude-tracker --help`
Expected: Shows all commands including hook commands

**Step 5: Commit**

```bash
git add internal/client/ internal/hooks/ cmd/
git commit -m "feat: add hook command handlers and client"
```

---

## Task 8: Tmux Integration

**Files:**
- Create: `internal/tmux/tmux.go`
- Create: `internal/tmux/tmux_test.go`

**Step 1: Write tmux integration tests**

```go
// internal/tmux/tmux_test.go
package tmux

import (
	"strings"
	"testing"
)

func TestDetectQuestion(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "simple question",
			content: "What would you like to do?",
			want:    true,
		},
		{
			name:    "would you like",
			content: "Would you like me to proceed with this change?",
			want:    true,
		},
		{
			name:    "should I",
			content: "Should I create the file?",
			want:    true,
		},
		{
			name:    "do you want",
			content: "Do you want me to continue?",
			want:    true,
		},
		{
			name:    "which option",
			content: "Which option do you prefer?\nA. Option one\nB. Option two",
			want:    true,
		},
		{
			name:    "no question",
			content: "I've completed the task.\n> ",
			want:    false,
		},
		{
			name:    "code with question mark",
			content: "const isValid = value ? true : false;",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectQuestion(tt.content); got != tt.want {
				t.Errorf("DetectQuestion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDetectPrompt(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "angle bracket prompt",
			content: "Some output\n> ",
			want:    true,
		},
		{
			name:    "question prompt",
			content: "Some output\n? ",
			want:    true,
		},
		{
			name:    "no prompt",
			content: "Still processing...",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectPrompt(tt.content); got != tt.want {
				t.Errorf("DetectPrompt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDetectApproval(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "allow prompt",
			content: "Allow this action? [Y/n]",
			want:    true,
		},
		{
			name:    "yes no prompt",
			content: "Proceed? (yes/no)",
			want:    true,
		},
		{
			name:    "no approval",
			content: "Regular output here",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectApproval(tt.content); got != tt.want {
				t.Errorf("DetectApproval() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDetectThinking(t *testing.T) {
	spinners := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

	for _, s := range spinners {
		if !DetectThinking("Processing " + s) {
			t.Errorf("should detect spinner %s", s)
		}
	}

	if DetectThinking("Regular output") {
		t.Error("should not detect thinking without spinner")
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test ./internal/tmux/... -v`
Expected: FAIL (package doesn't exist)

**Step 3: Implement tmux integration**

```go
// internal/tmux/tmux.go
package tmux

import (
	"os/exec"
	"regexp"
	"strings"
)

var (
	// Question patterns
	questionPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\?\s*$`),                                  // Ends with ?
		regexp.MustCompile(`(?i)would you like`),                      // Would you like
		regexp.MustCompile(`(?i)should I`),                            // Should I
		regexp.MustCompile(`(?i)do you want`),                         // Do you want
		regexp.MustCompile(`(?i)which (option|one|approach)`),         // Which option
		regexp.MustCompile(`(?i)how would you like`),                  // How would you like
		regexp.MustCompile(`(?i)what (should|would|do)`),              // What should/would/do
		regexp.MustCompile(`(?i)^[A-D]\.\s+.+\n[A-D]\.\s+`),           // Multiple choice A. B. C.
		regexp.MustCompile(`(?i)^\d+\.\s+.+\n\d+\.\s+`),               // Numbered list 1. 2. 3.
	}

	// Approval patterns
	approvalPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\[Y/n\]`),
		regexp.MustCompile(`(?i)\[y/N\]`),
		regexp.MustCompile(`(?i)\(yes/no\)`),
		regexp.MustCompile(`(?i)Allow\??`),
		regexp.MustCompile(`(?i)Approve\??`),
		regexp.MustCompile(`(?i)Proceed\??`),
	}

	// Prompt patterns (at end of output)
	promptPatterns = []*regexp.Regexp{
		regexp.MustCompile(`>\s*$`),
		regexp.MustCompile(`\?\s*$`),
		regexp.MustCompile(`\$\s*$`),
	}

	// Spinner characters (thinking indicator)
	spinnerChars = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏", "◐", "◓", "◑", "◒"}

	// Code patterns to exclude from question detection
	codePatterns = []*regexp.Regexp{
		regexp.MustCompile(`[?:]\s*[a-zA-Z_]+\s*;`),  // Ternary operator
		regexp.MustCompile(`\?\.\w+`),                 // Optional chaining
		regexp.MustCompile(`\?\?`),                    // Nullish coalescing
	}
)

// CapturePane captures the content of a tmux pane.
func CapturePane(paneID string, lines int) (string, error) {
	cmd := exec.Command("tmux", "capture-pane", "-t", paneID, "-p", "-S", "-"+string(rune('0'+lines/10))+string(rune('0'+lines%10)))
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// CapturePaneN captures N lines from a pane.
func CapturePaneN(paneID string, lines int) (string, error) {
	arg := "-" + strings.TrimLeft(string(rune(lines)), "0")
	cmd := exec.Command("tmux", "capture-pane", "-t", paneID, "-p", "-S", arg)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// DetectQuestion returns true if the content appears to contain a question.
func DetectQuestion(content string) bool {
	// First, check if this looks like code
	for _, p := range codePatterns {
		if p.MatchString(content) {
			return false
		}
	}

	// Check question patterns
	for _, p := range questionPatterns {
		if p.MatchString(content) {
			return true
		}
	}
	return false
}

// DetectApproval returns true if the content shows an approval prompt.
func DetectApproval(content string) bool {
	for _, p := range approvalPatterns {
		if p.MatchString(content) {
			return true
		}
	}
	return false
}

// DetectPrompt returns true if the content ends with a prompt.
func DetectPrompt(content string) bool {
	trimmed := strings.TrimRight(content, "\n\r\t ")
	for _, p := range promptPatterns {
		if p.MatchString(trimmed) {
			return true
		}
	}
	return false
}

// DetectThinking returns true if the content shows a thinking spinner.
func DetectThinking(content string) bool {
	for _, s := range spinnerChars {
		if strings.Contains(content, s) {
			return true
		}
	}
	return false
}

// CheckPaneProcess checks if a pane has a specific process running.
func CheckPaneProcess(paneID string, processName string) (bool, error) {
	// Get the pane's PID
	cmd := exec.Command("tmux", "display-message", "-t", paneID, "-p", "#{pane_pid}")
	output, err := cmd.Output()
	if err != nil {
		return false, err
	}

	panePID := strings.TrimSpace(string(output))

	// Check if the process tree contains the process name
	cmd = exec.Command("pgrep", "-P", panePID, processName)
	err = cmd.Run()
	return err == nil, nil
}

// ListPanes returns all tmux pane IDs.
func ListPanes() ([]string, error) {
	cmd := exec.Command("tmux", "list-panes", "-a", "-F", "#{pane_id}")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var panes []string
	for _, line := range lines {
		if line != "" {
			panes = append(panes, line)
		}
	}
	return panes, nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/tmux/... -v`
Expected: PASS (at least the detection tests)

**Step 5: Commit**

```bash
git add internal/tmux/
git commit -m "feat: add tmux pane inspection and state detection"
```

---

## Task 9: Pane Polling

**Files:**
- Create: `internal/daemon/poller.go`
- Modify: `internal/daemon/daemon.go`

**Step 1: Create pane poller**

```go
// internal/daemon/poller.go
package daemon

import (
	"sync"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/session"
	"github.com/brycehanscomb/claude-tracker/internal/tmux"
)

// Poller periodically checks tmux panes for state changes.
type Poller struct {
	registry *session.Registry
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewPoller creates a new pane poller.
func NewPoller(registry *session.Registry) *Poller {
	return &Poller{
		registry: registry,
		stopCh:   make(chan struct{}),
	}
}

// Start begins polling.
func (p *Poller) Start() {
	p.wg.Add(1)
	go p.pollLoop()
}

// Stop halts polling.
func (p *Poller) Stop() {
	close(p.stopCh)
	p.wg.Wait()
}

func (p *Poller) pollLoop() {
	defer p.wg.Done()

	fastTicker := time.NewTicker(2 * time.Second)
	slowTicker := time.NewTicker(5 * time.Second)
	defer fastTicker.Stop()
	defer slowTicker.Stop()

	for {
		select {
		case <-fastTicker.C:
			p.pollActiveSessions()
		case <-slowTicker.C:
			p.pollWaitingSessions()
		case <-p.stopCh:
			return
		}
	}
}

func (p *Poller) pollActiveSessions() {
	sessions := p.registry.ListActive()
	for _, s := range sessions {
		if s.Mode != session.ModeTmux {
			continue
		}
		if s.State == session.StateThinking || s.State == session.StateToolRunning {
			p.inspectPane(s)
		}
	}
}

func (p *Poller) pollWaitingSessions() {
	sessions := p.registry.ListActive()
	for _, s := range sessions {
		if s.Mode != session.ModeTmux {
			continue
		}
		p.inspectPane(s)
	}
}

func (p *Poller) inspectPane(s *session.Session) {
	content, err := tmux.CapturePaneN(s.TmuxPane, 50)
	if err != nil {
		// Pane might be gone
		p.registry.Update(s.ID, func(sess *session.Session) {
			sess.SetState(session.StateDisconnected)
		})
		return
	}

	newState := p.detectState(content, s.State)
	if newState != s.State {
		p.registry.Update(s.ID, func(sess *session.Session) {
			sess.SetState(newState)
		})
	}
}

func (p *Poller) detectState(content string, currentState session.State) session.State {
	// Check for thinking indicator first
	if tmux.DetectThinking(content) {
		return session.StateThinking
	}

	// Check for approval prompt
	if tmux.DetectApproval(content) {
		return session.StateWaitingForApproval
	}

	// Check for prompt
	if tmux.DetectPrompt(content) {
		// Prompt is showing - check if there's a question
		if tmux.DetectQuestion(content) {
			return session.StateWaitingForClarification
		}
		return session.StateWaitingForInput
	}

	// If we were waiting and now there's no prompt, probably thinking
	if currentState == session.StateWaitingForInput ||
		currentState == session.StateWaitingForClarification ||
		currentState == session.StateWaitingForResponse {
		return session.StateThinking
	}

	// Keep current state
	return currentState
}
```

**Step 2: Update daemon to start poller**

Read the daemon.go file first to see current content:

```go
// internal/daemon/daemon.go - Add poller
// Add to Daemon struct:
//     poller   *Poller

// In Run(), after creating server, add:
//     d.poller = NewPoller(d.registry)
//     d.poller.Start()

// In Stop(), add before server stop:
//     if d.poller != nil {
//         d.poller.Stop()
//     }
```

**Step 3: Build and verify**

Run: `go build -o claude-tracker ./cmd/claude-tracker`
Expected: Builds successfully

**Step 4: Commit**

```bash
git add internal/daemon/
git commit -m "feat: add tmux pane polling for state detection"
```

---

## Task 10: Shell Completion

**Files:**
- Create: `internal/completion/completion.go`
- Modify: `cmd/claude-tracker/main.go`

**Step 1: Create completion generator**

```go
// internal/completion/completion.go
package completion

const BashCompletion = `#!/bin/bash

_claude_tracker_completions() {
    local cur prev commands
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"

    commands="daemon status list version help register end stop tool-start tool-end permission-request notification user-prompt pre-compact subagent-stop completion"

    case "${prev}" in
        daemon)
            COMPREPLY=($(compgen -W "--socket --cleanup-delay --help" -- "${cur}"))
            return 0
            ;;
        status|list)
            COMPREPLY=($(compgen -W "--socket --json --help" -- "${cur}"))
            return 0
            ;;
        completion)
            COMPREPLY=($(compgen -W "bash zsh fish" -- "${cur}"))
            return 0
            ;;
        claude-tracker)
            COMPREPLY=($(compgen -W "${commands}" -- "${cur}"))
            return 0
            ;;
    esac

    if [[ ${cur} == -* ]]; then
        COMPREPLY=($(compgen -W "--help --socket --json" -- "${cur}"))
        return 0
    fi

    COMPREPLY=($(compgen -W "${commands}" -- "${cur}"))
}

complete -F _claude_tracker_completions claude-tracker
`

const ZshCompletion = `#compdef claude-tracker

_claude_tracker() {
    local -a commands
    commands=(
        'daemon:Start the tracker daemon'
        'status:Check daemon status'
        'list:List all sessions'
        'version:Show version information'
        'help:Show help'
        'completion:Generate shell completion script'
        'register:Register a new session (hook)'
        'end:Mark session as ended (hook)'
        'stop:Claude finished responding (hook)'
        'tool-start:Tool execution started (hook)'
        'tool-end:Tool execution ended (hook)'
        'permission-request:Permission dialog shown (hook)'
        'notification:Handle notification (hook)'
        'user-prompt:User submitted prompt (hook)'
        'pre-compact:Context compaction (hook)'
        'subagent-stop:Subagent finished (hook)'
    )

    _arguments -C \
        '1: :->command' \
        '*:: :->args'

    case $state in
        command)
            _describe -t commands 'commands' commands
            ;;
        args)
            case $words[1] in
                daemon)
                    _arguments \
                        '--socket[Unix socket path]:path:_files' \
                        '--cleanup-delay[Time to keep ended sessions]:duration' \
                        '--help[Show help]'
                    ;;
                status|list)
                    _arguments \
                        '--socket[Unix socket path]:path:_files' \
                        '--json[Output as JSON]' \
                        '--help[Show help]'
                    ;;
                completion)
                    _arguments '1:shell:(bash zsh fish)'
                    ;;
            esac
            ;;
    esac
}

_claude_tracker "$@"
`

const FishCompletion = `# Fish completion for claude-tracker

set -l commands daemon status list version help completion register end stop tool-start tool-end permission-request notification user-prompt pre-compact subagent-stop

complete -c claude-tracker -f

complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a daemon -d 'Start the tracker daemon'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a status -d 'Check daemon status'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a list -d 'List all sessions'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a version -d 'Show version'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a help -d 'Show help'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a completion -d 'Generate completion script'

complete -c claude-tracker -n "__fish_seen_subcommand_from daemon" -l socket -d 'Unix socket path'
complete -c claude-tracker -n "__fish_seen_subcommand_from daemon" -l cleanup-delay -d 'Cleanup delay'
complete -c claude-tracker -n "__fish_seen_subcommand_from status list" -l socket -d 'Unix socket path'
complete -c claude-tracker -n "__fish_seen_subcommand_from status list" -l json -d 'JSON output'

complete -c claude-tracker -n "__fish_seen_subcommand_from completion" -a "bash zsh fish"
`
```

**Step 2: Add completion command to main.go**

Add this case to the switch in main():
```go
case "completion":
    runCompletion(os.Args[2:])
```

Add this function:
```go
func runCompletion(args []string) {
    if len(args) == 0 {
        fmt.Println("Usage: claude-tracker completion <shell>")
        fmt.Println("Shells: bash, zsh, fish")
        os.Exit(1)
    }

    switch args[0] {
    case "bash":
        fmt.Print(completion.BashCompletion)
    case "zsh":
        fmt.Print(completion.ZshCompletion)
    case "fish":
        fmt.Print(completion.FishCompletion)
    default:
        fmt.Fprintf(os.Stderr, "Unknown shell: %s\n", args[0])
        os.Exit(1)
    }
}
```

Add import: `"github.com/brycehanscomb/claude-tracker/internal/completion"`

**Step 3: Build and test completion**

Run: `go build -o claude-tracker ./cmd/claude-tracker && ./claude-tracker completion bash | head -5`
Expected: Shows bash completion script

**Step 4: Commit**

```bash
git add internal/completion/ cmd/
git commit -m "feat: add shell completion for bash, zsh, and fish"
```

---

## Task 11: Documentation

**Files:**
- Create: `README.md`
- Create: `docs/API.md`
- Create: `docs/HOOKS.md`

**Step 1: Create README**

```markdown
# claude-tracker

Track Claude Code sessions across tmux panes, exposing state via Unix socket API.

## Installation

```bash
go install github.com/brycehanscomb/claude-tracker/cmd/claude-tracker@latest
```

Or build from source:

```bash
git clone https://github.com/brycehanscomb/claude-tracker.git
cd claude-tracker
go build -o claude-tracker ./cmd/claude-tracker
```

## Quick Start

1. Start the daemon:

```bash
claude-tracker daemon
```

2. Configure Claude Code hooks (add to `~/.claude/settings.json`):

```json
{
  "hooks": {
    "SessionStart": [{ "command": "claude-tracker register" }],
    "SessionEnd": [{ "command": "claude-tracker end" }],
    "Stop": [{ "command": "claude-tracker stop" }],
    "PreToolUse": [{ "command": "claude-tracker tool-start" }],
    "PostToolUse": [{ "command": "claude-tracker tool-end" }],
    "PermissionRequest": [{ "command": "claude-tracker permission-request" }],
    "Notification": [{ "command": "claude-tracker notification" }],
    "UserPromptSubmit": [{ "command": "claude-tracker user-prompt" }]
  }
}
```

3. Query sessions:

```bash
# List all sessions
claude-tracker list

# JSON output
claude-tracker list --json

# Direct API query
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions
```

## Session States

| State | Description |
|-------|-------------|
| `thinking` | Claude is generating a response |
| `tool_running` | A tool is executing |
| `waiting_for_approval` | Permission dialog shown |
| `waiting_for_elicitation` | MCP elicitation dialog |
| `waiting_for_clarification` | Claude asked a question |
| `waiting_for_input` | Ready for user input |
| `waiting_for_response` | Awaiting response (hooks_only mode) |
| `idle` | Session idle for 60+ seconds |
| `ended` | Session terminated |
| `disconnected` | Pane exists but process gone |

## Shell Completion

```bash
# Bash
claude-tracker completion bash > /usr/local/etc/bash_completion.d/claude-tracker

# Zsh
claude-tracker completion zsh > ~/.zsh/completions/_claude-tracker

# Fish
claude-tracker completion fish > ~/.config/fish/completions/claude-tracker.fish
```

## Documentation

- [API Reference](docs/API.md)
- [Hooks Guide](docs/HOOKS.md)
- [Design Document](docs/plans/2026-01-08-claude-tracker-design.md)

## License

MIT
```

**Step 2: Create API.md**

```markdown
# API Reference

claude-tracker exposes an HTTP API over a Unix socket.

## Socket Location

Default: `~/.claude-tracker/claude-tracker.sock`

Override with `--socket` flag or `CLAUDE_TRACKER_SOCKET` environment variable.

## Making Requests

```bash
curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions
```

## Endpoints

### GET /sessions

List all tracked sessions.

**Response:**
```json
[
  {
    "id": "sess_abc123",
    "mode": "tmux",
    "tmux_pane": "%5",
    "pid": 12345,
    "working_dir": "/home/user/project",
    "project_name": "project",
    "started_at": "2026-01-08T10:30:00Z",
    "state": "thinking",
    "state_updated_at": "2026-01-08T10:35:22Z",
    "ended_at": null
  }
]
```

### GET /sessions/:id

Get a specific session by ID.

**Response:** Same as single session object above.

### POST /sessions

Register a new session (used by hooks).

**Request:**
```json
{
  "id": "sess_abc123",
  "tmux_pane": "%5",
  "pid": 12345,
  "working_dir": "/home/user/project",
  "project_name": "project"
}
```

### PATCH /sessions/:id

Update session state.

**Request:**
```json
{
  "state": "tool_running"
}
```

### DELETE /sessions/:id

Mark session as ended.

### GET /help

Human-readable endpoint list.

### GET /openapi.json

OpenAPI specification.
```

**Step 3: Create HOOKS.md**

```markdown
# Hooks Guide

claude-tracker integrates with Claude Code via hooks.

## Configuration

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

## Hook Commands

| Command | Hook | State Transition |
|---------|------|------------------|
| `register` | SessionStart | Creates session |
| `end` | SessionEnd | → `ended` |
| `stop` | Stop | → `waiting_for_response` |
| `tool-start` | PreToolUse | → `tool_running` |
| `tool-end` | PostToolUse | → `thinking` |
| `permission-request` | PermissionRequest | → `waiting_for_approval` |
| `notification` | Notification | → `idle` or `waiting_for_elicitation` |
| `user-prompt` | UserPromptSubmit | → `thinking` |

## Environment Variables

Hooks can use these environment variables:

- `CLAUDE_SESSION_ID` - Unique session identifier
- `CLAUDE_PROJECT_DIR` - Project root directory
- `TMUX_PANE` - Tmux pane ID (if in tmux)

## Custom Socket Location

Set `CLAUDE_TRACKER_SOCKET` to override the default socket path:

```json
{
  "hooks": {
    "SessionStart": [{
      "command": "CLAUDE_TRACKER_SOCKET=/custom/path.sock claude-tracker register"
    }]
  }
}
```

## Debugging

Set `CLAUDE_TRACKER_DEBUG=1` to see hook errors:

```bash
CLAUDE_TRACKER_DEBUG=1 claude-tracker register
```
```

**Step 4: Commit documentation**

```bash
git add README.md docs/
git commit -m "docs: add README, API reference, and hooks guide"
```

---

## Task 12: Final Integration Test

**Step 1: Build final binary**

Run: `go build -o claude-tracker ./cmd/claude-tracker`

**Step 2: Run all tests**

Run: `go test ./... -v`
Expected: All tests pass

**Step 3: Manual integration test**

```bash
# Terminal 1: Start daemon
./claude-tracker daemon

# Terminal 2: Simulate a session
export CLAUDE_SESSION_ID=test_session
export TMUX_PANE=%0
export CLAUDE_PROJECT_DIR=/tmp/test

./claude-tracker register
./claude-tracker list
./claude-tracker tool-start
./claude-tracker list
./claude-tracker tool-end
./claude-tracker list
./claude-tracker end
./claude-tracker list
```

**Step 4: Final commit**

```bash
git add -A
git commit -m "feat: complete claude-tracker implementation"
```

---

## Task 13: Push to GitHub

**Step 1: Add remote and push**

```bash
git remote add origin https://github.com/brycehanscomb/claude-tracker.git
git branch -M main
git push -u origin main
```

---

## Summary

This plan creates a complete claude-tracker implementation with:

1. **Session tracking** via hooks and tmux pane inspection
2. **Unix socket API** for secure local access
3. **10 distinct states** with smart detection
4. **Shell completion** for bash, zsh, and fish
5. **Comprehensive documentation**

Total tasks: 13
Estimated commits: 12
