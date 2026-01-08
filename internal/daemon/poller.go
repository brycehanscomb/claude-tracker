// internal/daemon/poller.go
package daemon

import (
	"sync"
	"syscall"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/session"
	"github.com/brycehanscomb/claude-tracker/internal/tmux"
)

// processExists checks if a process with the given PID is still running.
func processExists(pid int) bool {
	if pid <= 0 {
		return false
	}
	// On Unix, sending signal 0 checks if process exists without affecting it
	err := syscall.Kill(pid, 0)
	return err == nil
}

// Poller periodically checks tmux panes for state changes.
type Poller struct {
	registry *session.Registry
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewPoller creates a new pane poller.
func NewPoller(registry *session.Registry) *Poller {
	return &Poller{
		registry: registry,
		stopCh:   make(chan struct{}),
	}
}

// Start begins polling.
func (p *Poller) Start() {
	p.wg.Add(1)
	go p.pollLoop()
}

// Stop halts polling.
func (p *Poller) Stop() {
	close(p.stopCh)
	p.wg.Wait()
}

func (p *Poller) pollLoop() {
	defer p.wg.Done()

	fastTicker := time.NewTicker(2 * time.Second)
	slowTicker := time.NewTicker(5 * time.Second)
	defer fastTicker.Stop()
	defer slowTicker.Stop()

	for {
		select {
		case <-fastTicker.C:
			p.pollActiveSessions()
		case <-slowTicker.C:
			p.pollWaitingSessions()
		case <-p.stopCh:
			return
		}
	}
}

func (p *Poller) pollActiveSessions() {
	sessions := p.registry.ListActive()
	for _, s := range sessions {
		if s.Mode != session.ModeTmux {
			continue
		}
		if s.State == session.StateThinking || s.State == session.StateToolRunning {
			p.inspectPane(s)
		}
	}
}

func (p *Poller) pollWaitingSessions() {
	sessions := p.registry.ListActive()
	for _, s := range sessions {
		if s.Mode != session.ModeTmux {
			continue
		}
		p.inspectPane(s)
	}
}

func (p *Poller) inspectPane(s *session.Session) {
	// Check if the session's process is still alive
	if !processExists(s.PID) {
		p.registry.Update(s.ID, func(sess *session.Session) {
			sess.End()
		})
		return
	}

	content, err := tmux.CapturePaneN(s.TmuxPane, 50)
	if err != nil {
		// Pane might be gone but process still exists - mark disconnected
		p.registry.Update(s.ID, func(sess *session.Session) {
			sess.SetState(session.StateDisconnected)
		})
		return
	}

	newState := p.detectState(content, s.State)
	if newState != s.State {
		p.registry.Update(s.ID, func(sess *session.Session) {
			sess.SetState(newState)
		})
	}
}

func (p *Poller) detectState(content string, currentState session.State) session.State {
	// Check for thinking indicator first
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
