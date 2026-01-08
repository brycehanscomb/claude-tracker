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
