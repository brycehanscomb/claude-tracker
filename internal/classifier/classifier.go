// internal/classifier/classifier.go
package classifier

import (
	"github.com/brycehanscomb/claude-tracker/internal/session"
	"github.com/brycehanscomb/claude-tracker/internal/tmux"
)

// Classify determines the session state based on pane content.
// It checks various patterns in priority order and returns the appropriate state.
func Classify(content string, currentState session.State) session.State {
	// Check for elicitation UI first (multi-select questions from AskUserQuestion)
	// This must come before thinking detection as elicitation UI doesn't have spinners
	if tmux.DetectElicitation(content) {
		return session.StateWaitingForElicitation
	}

	// Check for thinking indicator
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
