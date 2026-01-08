// cmd/claude-tracker/main.go
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("claude-tracker: track Claude Code sessions")
		fmt.Println("\nUsage: claude-tracker <command>")
		fmt.Println("\nCommands:")
		fmt.Println("  daemon     Start the tracker daemon")
		fmt.Println("  status     Check daemon status")
		fmt.Println("  --help     Show this help")
		os.Exit(0)
	}

	switch os.Args[1] {
	case "--help", "-h":
		fmt.Println("claude-tracker: track Claude Code sessions")
		fmt.Println("\nUsage: claude-tracker <command>")
		fmt.Println("\nCommands:")
		fmt.Println("  daemon     Start the tracker daemon")
		fmt.Println("  status     Check daemon status")
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
