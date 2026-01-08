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
	sessionID := os.Getenv("CLAUDE_SESSION_ID")
	if sessionID == "" {
		return fmt.Errorf("CLAUDE_SESSION_ID not set")
	}
	return h.client.UpdateState(sessionID, "thinking")
}

// SubagentStop handles SubagentStop hook.
func (h *Handler) SubagentStop() error {
	return h.Stop()
}

func generateSessionID() string {
	return fmt.Sprintf("sess_%d", os.Getpid())
}
