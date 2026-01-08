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
