// internal/tmux/tmux.go
package tmux

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

var (
	// Question patterns
	questionPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\?\s*$`),                          // Ends with ?
		regexp.MustCompile(`(?i)would you like`),              // Would you like
		regexp.MustCompile(`(?i)should I`),                    // Should I
		regexp.MustCompile(`(?i)do you want`),                 // Do you want
		regexp.MustCompile(`(?i)which (option|one|approach)`), // Which option
		regexp.MustCompile(`(?i)how would you like`),          // How would you like
		regexp.MustCompile(`(?i)what (should|would|do)`),      // What should/would/do
	}

	// Approval patterns
	approvalPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\[Y/n\]`),
		regexp.MustCompile(`(?i)\[y/N\]`),
		regexp.MustCompile(`(?i)\(yes/no\)`),
		regexp.MustCompile(`(?i)Allow\??`),
		regexp.MustCompile(`(?i)Approve\??`),
		regexp.MustCompile(`(?i)Proceed\??`),
	}

	// Prompt patterns (at end of output)
	promptPatterns = []*regexp.Regexp{
		regexp.MustCompile(`>\s*$`),
		regexp.MustCompile(`\?\s*$`),
		regexp.MustCompile(`\$\s*$`),
	}

	// Spinner characters (thinking indicator)
	spinnerChars = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏", "◐", "◓", "◑", "◒"}

	// Code patterns to exclude from question detection
	codePatterns = []*regexp.Regexp{
		regexp.MustCompile(`[?:]\s*[a-zA-Z_]+\s*;`), // Ternary operator
		regexp.MustCompile(`\?\.\w+`),               // Optional chaining
		regexp.MustCompile(`\?\?`),                  // Nullish coalescing
	}
)

// CapturePaneN captures N lines from a pane.
func CapturePaneN(paneID string, lines int) (string, error) {
	cmd := exec.Command("tmux", "capture-pane", "-t", paneID, "-p", "-S", fmt.Sprintf("-%d", lines))
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// DetectQuestion returns true if the content appears to contain a question.
func DetectQuestion(content string) bool {
	// First, check if this looks like code
	for _, p := range codePatterns {
		if p.MatchString(content) {
			return false
		}
	}

	// Check question patterns
	for _, p := range questionPatterns {
		if p.MatchString(content) {
			return true
		}
	}
	return false
}

// DetectApproval returns true if the content shows an approval prompt.
func DetectApproval(content string) bool {
	for _, p := range approvalPatterns {
		if p.MatchString(content) {
			return true
		}
	}
	return false
}

// DetectPrompt returns true if the content ends with a prompt.
func DetectPrompt(content string) bool {
	trimmed := strings.TrimRight(content, "\n\r\t ")
	for _, p := range promptPatterns {
		if p.MatchString(trimmed) {
			return true
		}
	}
	return false
}

// DetectThinking returns true if the content shows a thinking spinner.
func DetectThinking(content string) bool {
	for _, s := range spinnerChars {
		if strings.Contains(content, s) {
			return true
		}
	}
	return false
}

// ListPanes returns all tmux pane IDs.
func ListPanes() ([]string, error) {
	cmd := exec.Command("tmux", "list-panes", "-a", "-F", "#{pane_id}")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var panes []string
	for _, line := range lines {
		if line != "" {
			panes = append(panes, line)
		}
	}
	return panes, nil
}
