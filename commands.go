package main

import (
	"fmt"
	"io"
	"strings"
)

// handleCommand executes the parsed RESP command and writes the response to w.
func handleCommand(w io.Writer, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("no command provided")
	}

	cmd := strings.ToUpper(args[0])
	switch cmd {
	case "PING":
		if len(args) == 1 {
			return writeSimpleString(w, "PONG")
		}
		if len(args) == 2 {
			return writeBulkString(w, args[1])
		}
		return writeError(w, "wrong number of arguments for 'ping'")
	case "ECHO":
		if len(args) != 2 {
			return writeError(w, "wrong number of arguments for 'echo'")
		}
		return writeBulkString(w, args[1])
	default:
		return writeError(w, "unknown command")
	}
}
