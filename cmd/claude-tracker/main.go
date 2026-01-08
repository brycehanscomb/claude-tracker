// cmd/claude-tracker/main.go
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/brycehanscomb/claude-tracker/internal/daemon"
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
	case "version", "--version", "-v":
		fmt.Printf("claude-tracker %s\n", version)
	case "help", "--help", "-h":
		printUsage()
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
