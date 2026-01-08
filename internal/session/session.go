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
