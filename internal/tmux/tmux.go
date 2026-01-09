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

	// Prompt patterns (matches > prompt with optional whitespace including non-breaking space)
	// Claude Code uses non-breaking space (\u00a0) after the prompt character
	promptPatterns = []*regexp.Regexp{
		regexp.MustCompile(`^>[\s\x{00a0}]*$`),  // > alone on a line
		regexp.MustCompile(`^\?[\s\x{00a0}]*$`), // ? alone on a line
		regexp.MustCompile(`^\$[\s\x{00a0}]*$`), // $ alone on a line
	}

	// Spinner characters (thinking indicator)
	spinnerChars = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏", "◐", "◓", "◑", "◒"}

	// Code patterns to exclude from question detection
	codePatterns = []*regexp.Regexp{
		regexp.MustCompile(`[?:]\s*[a-zA-Z_]+\s*;`), // Ternary operator
		regexp.MustCompile(`\?\.\w+`),               // Optional chaining
		regexp.MustCompile(`\?\?`),                  // Nullish coalescing
	}

	// Elicitation patterns (multi-select UI from AskUserQuestion tool)
	elicitationPatterns = []*regexp.Regexp{
		regexp.MustCompile(`Enter to select`),
		regexp.MustCompile(`Tab/Arrow keys to navigate`),
		regexp.MustCompile(`Esc to cancel`),
	}

	// Separator line character (box drawing horizontal)
	separatorChar = '─' // U+2500
)

// TUIFrame represents the parsed structure of Claude Code's TUI.
type TUIFrame struct {
	Content    []string // Lines of content above the prompt area
	PromptLine string   // The prompt line (between separators)
	Footer     string   // The footer line (below second separator)
	HasFrame   bool     // Whether a valid frame structure was found
}

// isSeparatorLine returns true if the line consists mostly of separator characters.
func isSeparatorLine(line string) bool {
	if len(line) < 10 {
		return false
	}
	count := 0
	for _, r := range line {
		if r == separatorChar {
			count++
		}
	}
	// At least 80% of the line should be separator chars
	return float64(count)/float64(len([]rune(line))) > 0.8
}

// IsPromptEmpty returns true if the prompt line is empty (just ">" with whitespace).
func (f *TUIFrame) IsPromptEmpty() bool {
	if !f.HasFrame {
		return false
	}
	// Remove leading whitespace, the >, and trailing whitespace (including nbsp)
	trimmed := strings.TrimLeft(f.PromptLine, " \t")
	if !strings.HasPrefix(trimmed, ">") {
		return false
	}
	// Check what's after the >
	afterPrompt := strings.TrimPrefix(trimmed, ">")
	// Trim regular whitespace and non-breaking space
	afterPrompt = strings.Trim(afterPrompt, " \t\u00a0")
	return afterPrompt == ""
}

// ParseTUI parses tmux pane content into Claude Code's TUI structure.
// Claude Code's TUI has this structure:
//
//	[content...]
//	──────────────────── (separator 1)
//	>                    (prompt line)
//	──────────────────── (separator 2)
//	  ⏵⏵ status...       (footer)
func ParseTUI(content string) TUIFrame {
	lines := strings.Split(content, "\n")
	frame := TUIFrame{}

	// Find separator lines from the end
	var separatorIndices []int
	for i := len(lines) - 1; i >= 0 && len(separatorIndices) < 2; i-- {
		if isSeparatorLine(lines[i]) {
			separatorIndices = append([]int{i}, separatorIndices...)
		}
	}

	if len(separatorIndices) < 2 {
		// No valid frame found
		return frame
	}

	sep1, sep2 := separatorIndices[0], separatorIndices[1]

	// Prompt line is between the two separators
	if sep2-sep1 == 2 {
		frame.PromptLine = lines[sep1+1]
		frame.HasFrame = true
	}

	// Footer is after the second separator
	if sep2+1 < len(lines) {
		frame.Footer = lines[sep2+1]
	}

	// Content is everything before the first separator
	if sep1 > 0 {
		frame.Content = lines[:sep1]
	}

	return frame
}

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

// DetectPrompt returns true if a prompt line is found near the end of the content.
// It first tries semantic parsing of Claude Code's TUI structure, then falls back
// to pattern matching if no frame is found.
func DetectPrompt(content string) bool {
	// Try semantic parsing first
	frame := ParseTUI(content)
	if frame.HasFrame {
		// Check if prompt line starts with > (with optional whitespace/nbsp)
		trimmed := strings.TrimLeft(frame.PromptLine, " \t")
		if strings.HasPrefix(trimmed, ">") {
			return true
		}
	}

	// Fallback: check last 10 lines for prompt patterns
	lines := strings.Split(content, "\n")
	start := len(lines) - 10
	if start < 0 {
		start = 0
	}
	for i := start; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r\t ")
		for _, p := range promptPatterns {
			if p.MatchString(line) {
				return true
			}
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

// DetectElicitation returns true if the content shows an elicitation UI (multi-select question).
func DetectElicitation(content string) bool {
	for _, p := range elicitationPatterns {
		if p.MatchString(content) {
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
