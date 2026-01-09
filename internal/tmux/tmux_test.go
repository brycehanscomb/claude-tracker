// internal/tmux/tmux_test.go
package tmux

import (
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

func TestDetectElicitation(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name: "multi-select UI",
			content: `Which features would you like to explore?

> 1. [ ] Session management
  2. [ ] State detection

Enter to select · Tab/Arrow keys to navigate · Esc to cancel`,
			want: true,
		},
		{
			name:    "enter to select pattern",
			content: "Enter to select",
			want:    true,
		},
		{
			name:    "tab arrow keys pattern",
			content: "Tab/Arrow keys to navigate",
			want:    true,
		},
		{
			name:    "esc to cancel pattern",
			content: "Esc to cancel",
			want:    true,
		},
		{
			name:    "regular question",
			content: "What would you like to do?",
			want:    false,
		},
		{
			name:    "regular prompt",
			content: "Some output\n> ",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectElicitation(tt.content); got != tt.want {
				t.Errorf("DetectElicitation() = %v, want %v", got, tt.want)
			}
		})
	}
}
