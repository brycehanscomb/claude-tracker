// internal/daemon/server.go
package daemon

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/session"
)

// Server is an HTTP server that listens on a Unix socket.
type Server struct {
	socketPath string
	registry   *session.Registry
	listener   net.Listener
	httpServer *http.Server
}

// NewServer creates a new Unix socket HTTP server.
func NewServer(socketPath string, registry *session.Registry) *Server {
	return &Server{
		socketPath: socketPath,
		registry:   registry,
	}
}

// Start begins listening on the Unix socket and serving requests.
func (s *Server) Start() error {
	// Remove any existing socket file
	if err := os.Remove(s.socketPath); err != nil && !os.IsNotExist(err) {
		return err
	}

	listener, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return err
	}
	s.listener = listener

	// Set socket permissions to 0600 (owner read/write only)
	if err := os.Chmod(s.socketPath, 0600); err != nil {
		listener.Close()
		return err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/sessions", s.handleSessions)
	mux.HandleFunc("/sessions/", s.handleSession)
	mux.HandleFunc("/help", s.handleHelp)
	mux.HandleFunc("/openapi.json", s.handleOpenAPI)

	s.httpServer = &http.Server{Handler: mux}

	return s.httpServer.Serve(listener)
}

// Stop gracefully shuts down the server.
func (s *Server) Stop() error {
	if s.httpServer == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(ctx)
}

// handleSessions handles GET /sessions and POST /sessions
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

// handleSession handles GET/PATCH/DELETE /sessions/:id
func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	// Extract session ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/sessions/")
	if path == "" || strings.Contains(path, "/") {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}
	sessionID := path

	switch r.Method {
	case http.MethodGet:
		s.getSession(w, r, sessionID)
	case http.MethodPatch:
		s.updateSession(w, r, sessionID)
	case http.MethodDelete:
		s.deleteSession(w, r, sessionID)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// listSessions returns all sessions.
func (s *Server) listSessions(w http.ResponseWriter, r *http.Request) {
	// Check for active_only query param
	activeOnly := r.URL.Query().Get("active") == "true"

	var sessions []*session.Session
	if activeOnly {
		sessions = s.registry.ListActive()
	} else {
		sessions = s.registry.List()
	}

	s.writeJSON(w, http.StatusOK, sessions)
}

// getSession returns a single session by ID.
func (s *Server) getSession(w http.ResponseWriter, r *http.Request, id string) {
	sess, ok := s.registry.Get(id)
	if !ok {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}
	s.writeJSON(w, http.StatusOK, sess)
}

// CreateSessionRequest is the request body for creating a session.
type CreateSessionRequest struct {
	ID          string `json:"id"`
	Mode        string `json:"mode"`
	TmuxPane    string `json:"tmux_pane,omitempty"`
	PID         int    `json:"pid"`
	WorkingDir  string `json:"working_dir"`
	ProjectName string `json:"project_name"`
}

// createSession creates a new session.
func (s *Server) createSession(w http.ResponseWriter, r *http.Request) {
	var req CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.ID == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	// Check if session already exists
	if _, exists := s.registry.Get(req.ID); exists {
		http.Error(w, "session already exists", http.StatusConflict)
		return
	}

	// Parse mode
	var mode session.Mode
	switch req.Mode {
	case "tmux":
		mode = session.ModeTmux
	case "hooks_only":
		mode = session.ModeHooksOnly
	case "recovered":
		mode = session.ModeRecovered
	default:
		mode = session.ModeTmux // default
	}

	sess := session.NewSession(req.ID, mode, req.TmuxPane, req.PID, req.WorkingDir, req.ProjectName)
	s.registry.Add(sess)

	s.writeJSON(w, http.StatusCreated, sess)
}

// UpdateSessionRequest is the request body for updating a session.
type UpdateSessionRequest struct {
	State *string `json:"state,omitempty"`
	End   *bool   `json:"end,omitempty"`
}

// updateSession updates an existing session.
func (s *Server) updateSession(w http.ResponseWriter, r *http.Request, id string) {
	var req UpdateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	sess, ok := s.registry.Get(id)
	if !ok {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}

	// Update state if provided
	if req.State != nil {
		var state session.State
		if err := json.Unmarshal([]byte(`"`+*req.State+`"`), &state); err != nil {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}
		sess.SetState(state)
	}

	// End session if requested
	if req.End != nil && *req.End {
		sess.End()
	}

	s.writeJSON(w, http.StatusOK, sess)
}

// deleteSession removes a session from the registry.
func (s *Server) deleteSession(w http.ResponseWriter, r *http.Request, id string) {
	if _, ok := s.registry.Get(id); !ok {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}

	s.registry.Remove(id)
	w.WriteHeader(http.StatusNoContent)
}

// handleHelp returns API documentation.
func (s *Server) handleHelp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	help := map[string]interface{}{
		"name":    "claude-tracker daemon API",
		"version": "1.0.0",
		"endpoints": []map[string]string{
			{"method": "GET", "path": "/sessions", "description": "List all sessions"},
			{"method": "POST", "path": "/sessions", "description": "Create a new session"},
			{"method": "GET", "path": "/sessions/:id", "description": "Get a session by ID"},
			{"method": "PATCH", "path": "/sessions/:id", "description": "Update a session"},
			{"method": "DELETE", "path": "/sessions/:id", "description": "Delete a session"},
			{"method": "GET", "path": "/help", "description": "Show this help"},
			{"method": "GET", "path": "/openapi.json", "description": "OpenAPI specification"},
		},
	}
	s.writeJSON(w, http.StatusOK, help)
}

// handleOpenAPI returns the OpenAPI specification.
func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	spec := map[string]interface{}{
		"openapi": "3.0.0",
		"info": map[string]string{
			"title":   "claude-tracker daemon API",
			"version": "1.0.0",
		},
		"paths": map[string]interface{}{
			"/sessions": map[string]interface{}{
				"get": map[string]interface{}{
					"summary": "List all sessions",
					"responses": map[string]interface{}{
						"200": map[string]string{"description": "List of sessions"},
					},
				},
				"post": map[string]interface{}{
					"summary": "Create a new session",
					"responses": map[string]interface{}{
						"201": map[string]string{"description": "Session created"},
						"400": map[string]string{"description": "Invalid request"},
						"409": map[string]string{"description": "Session already exists"},
					},
				},
			},
			"/sessions/{id}": map[string]interface{}{
				"get": map[string]interface{}{
					"summary": "Get a session by ID",
					"responses": map[string]interface{}{
						"200": map[string]string{"description": "Session details"},
						"404": map[string]string{"description": "Session not found"},
					},
				},
				"patch": map[string]interface{}{
					"summary": "Update a session",
					"responses": map[string]interface{}{
						"200": map[string]string{"description": "Session updated"},
						"400": map[string]string{"description": "Invalid request"},
						"404": map[string]string{"description": "Session not found"},
					},
				},
				"delete": map[string]interface{}{
					"summary": "Delete a session",
					"responses": map[string]interface{}{
						"204": map[string]string{"description": "Session deleted"},
						"404": map[string]string{"description": "Session not found"},
					},
				},
			},
			"/help": map[string]interface{}{
				"get": map[string]interface{}{
					"summary": "API help",
					"responses": map[string]interface{}{
						"200": map[string]string{"description": "API documentation"},
					},
				},
			},
			"/openapi.json": map[string]interface{}{
				"get": map[string]interface{}{
					"summary": "OpenAPI specification",
					"responses": map[string]interface{}{
						"200": map[string]string{"description": "OpenAPI spec"},
					},
				},
			},
		},
	}
	s.writeJSON(w, http.StatusOK, spec)
}

// writeJSON writes a JSON response.
func (s *Server) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
