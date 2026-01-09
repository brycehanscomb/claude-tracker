// internal/classifier/classifier_test.go
package classifier

import (
	"testing"

	"github.com/brycehanscomb/claude-tracker/internal/session"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		currentState session.State
		want         session.State
	}{
		// Elicitation tests
		{
			name: "multi-select elicitation UI",
			content: `Which features would you like to explore?

> 1. [ ] Session management
  2. [ ] State detection

Enter to select · Tab/Arrow keys to navigate · Esc to cancel`,
			currentState: session.StateThinking,
			want:         session.StateWaitingForElicitation,
		},
		{
			name:         "elicitation with enter to select",
			content:      "Select an option:\nEnter to select",
			currentState: session.StateThinking,
			want:         session.StateWaitingForElicitation,
		},
		{
			name:         "elicitation with tab/arrow keys",
			content:      "Choose:\nTab/Arrow keys to navigate",
			currentState: session.StateUnknown,
			want:         session.StateWaitingForElicitation,
		},

		// Thinking tests
		{
			name:         "thinking spinner braille",
			content:      "Processing ⠋ Loading...",
			currentState: session.StateUnknown,
			want:         session.StateThinking,
		},
		{
			name:         "thinking spinner circle",
			content:      "Working ◐",
			currentState: session.StateWaitingForInput,
			want:         session.StateThinking,
		},

		// Approval tests
		{
			name:         "approval Y/n prompt",
			content:      "Allow this action? [Y/n]",
			currentState: session.StateThinking,
			want:         session.StateWaitingForApproval,
		},
		{
			name:         "approval yes/no prompt",
			content:      "Proceed with changes? (yes/no)",
			currentState: session.StateThinking,
			want:         session.StateWaitingForApproval,
		},
		{
			name:         "approval Allow prompt",
			content:      "Allow?",
			currentState: session.StateUnknown,
			want:         session.StateWaitingForApproval,
		},

		// Prompt with question tests
		{
			name:         "prompt with question",
			content:      "What would you like to do?\n> ",
			currentState: session.StateThinking,
			want:         session.StateWaitingForClarification,
		},
		{
			name:         "prompt with should I",
			content:      "Should I create the file?\n> ",
			currentState: session.StateUnknown,
			want:         session.StateWaitingForClarification,
		},

		// Plain prompt tests
		{
			name:         "plain prompt",
			content:      "Task completed.\n> ",
			currentState: session.StateThinking,
			want:         session.StateWaitingForInput,
		},

		// State transition tests
		{
			name:         "waiting to thinking when prompt disappears",
			content:      "Processing something...",
			currentState: session.StateWaitingForInput,
			want:         session.StateThinking,
		},
		{
			name:         "clarification to thinking when prompt disappears",
			content:      "Working on it...",
			currentState: session.StateWaitingForClarification,
			want:         session.StateThinking,
		},
		{
			name:         "response to thinking when prompt disappears",
			content:      "Generating response...",
			currentState: session.StateWaitingForResponse,
			want:         session.StateThinking,
		},

		// Keep current state tests
		{
			name:         "keep unknown state",
			content:      "Some random output",
			currentState: session.StateUnknown,
			want:         session.StateUnknown,
		},
		{
			name:         "keep tool running state",
			content:      "Running command...",
			currentState: session.StateToolRunning,
			want:         session.StateToolRunning,
		},
		{
			name:         "keep idle state",
			content:      "Idle output",
			currentState: session.StateIdle,
			want:         session.StateIdle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Classify(tt.content, tt.currentState)
			if got != tt.want {
				t.Errorf("Classify() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClassify_ElicitationTakesPriority(t *testing.T) {
	// Elicitation should be detected even if other patterns are present
	content := `Would you like to proceed?

> 1. [ ] Yes
  2. [ ] No

Enter to select · Tab/Arrow keys to navigate · Esc to cancel`

	// This has both a question pattern AND elicitation pattern
	// Elicitation should win because it's checked first
	got := Classify(content, session.StateThinking)
	if got != session.StateWaitingForElicitation {
		t.Errorf("Expected elicitation to take priority, got %v", got)
	}
}

func TestClassify_ThinkingOverApproval(t *testing.T) {
	// If there's a spinner AND approval text, thinking wins
	// (This would be unusual but tests priority)
	content := "⠋ Allow? [Y/n]"

	got := Classify(content, session.StateUnknown)
	// Elicitation is checked first (no match), then thinking (matches)
	if got != session.StateThinking {
		t.Errorf("Expected thinking to take priority over approval when spinner present, got %v", got)
	}
}

func TestClassify_ApprovalOverPrompt(t *testing.T) {
	// Approval should be detected before plain prompt
	content := "Allow this? [Y/n]\n> "

	got := Classify(content, session.StateThinking)
	if got != session.StateWaitingForApproval {
		t.Errorf("Expected approval to take priority over prompt, got %v", got)
	}
}
