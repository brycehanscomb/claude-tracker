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
