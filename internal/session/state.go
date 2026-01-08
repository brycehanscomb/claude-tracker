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
