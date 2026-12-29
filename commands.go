package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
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
		if len(args) != 3 && len(args) != 5 {
			return writeError(w, "wrong number of arguments for 'set'")
		}
		var expiry time.Time
		if len(args) == 5 {
			if !strings.EqualFold(args[3], "EX") {
				return writeError(w, "syntax error")
			}
			secs, err := strconv.Atoi(args[4])
			if err != nil || secs <= 0 || secs > 1_000_000_000 {
				return writeError(w, "invalid expire time in 'set' command")
			}
			ttl := time.Duration(secs) * time.Second
			expiry = time.Now().Add(ttl)
		}
		s.store.Set(args[1], args[2], expiry)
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
			if s.store.Del(key) {
				deleted++
			}
		}
		return writeInteger(w, int64(deleted))
	default:
		return writeError(w, "unknown command")
	}
}
