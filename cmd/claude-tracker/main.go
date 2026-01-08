// cmd/claude-tracker/main.go
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/brycehanscomb/claude-tracker/internal/client"
	"github.com/brycehanscomb/claude-tracker/internal/completion"
	"github.com/brycehanscomb/claude-tracker/internal/daemon"
	"github.com/brycehanscomb/claude-tracker/internal/hooks"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "daemon":
		runDaemon(os.Args[2:])
	case "status":
		runStatus(os.Args[2:])
	case "list":
		runList(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Printf("claude-tracker %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	case "completion":
		runCompletion(os.Args[2:])

	// Hook commands
	case "register":
		runHookCommand(func(h *hooks.Handler) error { return h.Register() })
	case "end":
		runHookCommand(func(h *hooks.Handler) error { return h.End() })
	case "stop":
		runHookCommand(func(h *hooks.Handler) error { return h.Stop() })
	case "tool-start":
		runHookCommand(func(h *hooks.Handler) error { return h.ToolStart() })
	case "tool-end":
		runHookCommand(func(h *hooks.Handler) error { return h.ToolEnd() })
	case "permission-request":
		runHookCommand(func(h *hooks.Handler) error { return h.PermissionRequest() })
	case "notification":
		runHookCommand(func(h *hooks.Handler) error { return h.Notification() })
	case "user-prompt":
		runHookCommand(func(h *hooks.Handler) error { return h.UserPrompt() })
	case "pre-compact":
		runHookCommand(func(h *hooks.Handler) error { return h.PreCompact() })
	case "subagent-stop":
		runHookCommand(func(h *hooks.Handler) error { return h.SubagentStop() })

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		fmt.Fprintf(os.Stderr, "Run 'claude-tracker --help' for usage.\n")
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`claude-tracker - Track Claude Code sessions

Usage: claude-tracker <command> [options]

Commands:
  daemon      Start the tracker daemon
  status      Check daemon status and list sessions
  version     Show version information

Hook Commands (called by Claude Code hooks):
  register             Register a new session
  end                  Mark session as ended
  stop                 Claude finished responding
  tool-start           Tool execution started
  tool-end             Tool execution ended
  permission-request   Permission dialog shown
  notification         Handle notification
  user-prompt          User submitted a prompt
  pre-compact          Context compaction starting
  subagent-stop        Subagent finished

Run 'claude-tracker <command> --help' for command-specific help.`)
}

func runDaemon(args []string) {
	fs := flag.NewFlagSet("daemon", flag.ExitOnError)
	config := daemon.DefaultConfig()

	fs.StringVar(&config.SocketPath, "socket", config.SocketPath, "Unix socket path")
	fs.DurationVar(&config.CleanupDelay, "cleanup-delay", config.CleanupDelay, "Time to keep ended sessions")

	fs.Usage = func() {
		fmt.Println(`Start the tracker daemon

Usage: claude-tracker daemon [options]

Options:`)
		fs.PrintDefaults()
	}

	fs.Parse(args)

	d := daemon.New(config)
	if err := d.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "daemon error: %v\n", err)
		os.Exit(1)
	}
}

func runStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	config := daemon.DefaultConfig()

	fs.StringVar(&config.SocketPath, "socket", config.SocketPath, "Unix socket path")
	jsonOutput := fs.Bool("json", false, "Output as JSON")

	fs.Usage = func() {
		fmt.Println(`Check daemon status and list sessions

Usage: claude-tracker status [options]

Options:`)
		fs.PrintDefaults()
	}

	fs.Parse(args)

	// Check if socket exists
	if _, err := os.Stat(config.SocketPath); os.IsNotExist(err) {
		if *jsonOutput {
			fmt.Println(`{"running": false}`)
		} else {
			fmt.Println("Daemon is not running")
		}
		os.Exit(1)
	}

	if *jsonOutput {
		fmt.Println(`{"running": true, "socket": "` + config.SocketPath + `"}`)
	} else {
		fmt.Println("Daemon is running")
		fmt.Printf("Socket: %s\n", config.SocketPath)
	}
}

func runList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	config := daemon.DefaultConfig()

	fs.StringVar(&config.SocketPath, "socket", config.SocketPath, "Unix socket path")
	jsonOutput := fs.Bool("json", false, "Output as JSON")

	fs.Usage = func() {
		fmt.Println(`List all tracked sessions

Usage: claude-tracker list [options]

Options:`)
		fs.PrintDefaults()
	}

	fs.Parse(args)

	c := client.New(config.SocketPath)
	sessions, err := c.ListSessions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if *jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(sessions)
	} else {
		if len(sessions) == 0 {
			fmt.Println("No active sessions")
			return
		}
		for _, s := range sessions {
			fmt.Printf("%-20s %-25s %s\n", s["id"], s["state"], s["project_name"])
		}
	}
}

func runHookCommand(fn func(*hooks.Handler) error) {
	config := daemon.DefaultConfig()

	if sock := os.Getenv("CLAUDE_TRACKER_SOCKET"); sock != "" {
		config.SocketPath = sock
	}

	h := hooks.NewHandler(config.SocketPath)
	if err := fn(h); err != nil {
		if os.Getenv("CLAUDE_TRACKER_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "claude-tracker: %v\n", err)
		}
		os.Exit(0) // Exit 0 to not block Claude
	}
}

func runCompletion(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: claude-tracker completion <shell>")
		fmt.Println("Shells: bash, zsh, fish")
		os.Exit(1)
	}

	switch args[0] {
	case "bash":
		fmt.Print(completion.BashCompletion)
	case "zsh":
		fmt.Print(completion.ZshCompletion)
	case "fish":
		fmt.Print(completion.FishCompletion)
	default:
		fmt.Fprintf(os.Stderr, "Unknown shell: %s\n", args[0])
		os.Exit(1)
	}
}
