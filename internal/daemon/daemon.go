// internal/daemon/daemon.go
package daemon

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/brycehanscomb/claude-tracker/internal/session"
)

// Config holds daemon configuration.
type Config struct {
	SocketPath   string
	CleanupDelay time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	home, _ := os.UserHomeDir()
	return Config{
		SocketPath:   filepath.Join(home, ".claude-tracker", "claude-tracker.sock"),
		CleanupDelay: 5 * time.Minute,
	}
}

// Daemon manages the tracker daemon lifecycle.
type Daemon struct {
	config   Config
	registry *session.Registry
	server   *Server
	poller   *Poller
	stopCh   chan struct{}
}

// New creates a new daemon instance.
func New(config Config) *Daemon {
	return &Daemon{
		config:   config,
		registry: session.NewRegistry(),
		stopCh:   make(chan struct{}),
	}
}

// Run starts the daemon and blocks until stopped.
func (d *Daemon) Run() error {
	// Ensure socket directory exists
	socketDir := filepath.Dir(d.config.SocketPath)
	if err := os.MkdirAll(socketDir, 0700); err != nil {
		return fmt.Errorf("create socket dir: %w", err)
	}

	// Create server
	d.server = NewServer(d.config.SocketPath, d.registry)

	// Start cleanup goroutine
	go d.cleanupLoop()

	// Start poller
	d.poller = NewPoller(d.registry)
	d.poller.Start()

	// Handle signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\nShutting down...")
		d.Stop()
	}()

	fmt.Printf("claude-tracker daemon started\n")
	fmt.Printf("Socket: %s\n", d.config.SocketPath)

	// Start server (blocks)
	err := d.server.Start()
	if err != nil && err.Error() != "http: Server closed" {
		return err
	}
	return nil
}

// Stop gracefully stops the daemon.
func (d *Daemon) Stop() error {
	close(d.stopCh)
	if d.poller != nil {
		d.poller.Stop()
	}
	if d.server != nil {
		return d.server.Stop()
	}
	return nil
}

func (d *Daemon) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			removed := d.registry.Cleanup(d.config.CleanupDelay)
			if removed > 0 {
				fmt.Printf("Cleaned up %d ended session(s)\n", removed)
			}
		case <-d.stopCh:
			return
		}
	}
}
