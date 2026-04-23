package main

import (
	"flag"
	"fmt"
	"os"
)

// Command defines the interface for CLI commands.
type Command struct {
	Name        string
	Description string
	Execute     func(args []string) error
}

// Commands is a map of registered CLI commands.
var Commands = make(map[string]Command)

func registerCommand(cmd Command) {
	Commands[cmd.Name] = cmd
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: dox2md <command> [arguments]\n\n")
		fmt.Fprintf(os.Stderr, "Commands:\n")
		for _, cmd := range Commands {
			fmt.Fprintf(os.Stderr, "  %-10s %s\n", cmd.Name, cmd.Description)
		}
		fmt.Fprintf(os.Stderr, "\nUse \"dox2md <command> -h\" for more information about a command.\n")
	}

	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		os.Exit(1)
	}

	cmdName := args[0]
	cmd, ok := Commands[cmdName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmdName)
		flag.Usage()
		os.Exit(1)
	}

	if err := cmd.Execute(args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
