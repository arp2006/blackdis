package main

import (
	"fmt"
	"io"
	"strings"
)

// handleCommand executes the parsed RESP command and writes the response to w.
func (s *Server) handleCommand(w io.Writer, args []string) error {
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
	case "SET":
		if len(args) != 3 {
			return writeError(w, "wrong number of arguments for 'set'")
		}
		key := args[1]
		value := args[2]
		s.store.Set(key, value)
		return writeSimpleString(w, "OK")
	case "GET":
		if len(args) != 2 {
			return writeError(w, "wrong number of arguments for 'get'")
		}
		key := args[1]
		value, ok := s.store.Get(key)
		if !ok {
			return writeNullBulkString(w)
		}
		return writeBulkString(w, value)
	case "DEL":
		if len(args) < 2 {
			return writeError(w, "wrong number of arguments for 'del'")
		}
		deleted := 0
		for _, key := range args[1:] {
			if s.store.Delete(key) {
				deleted++
			}
		}
		return writeInteger(w, int64(deleted))
	default:
		return writeError(w, "unknown command")
	}
}
