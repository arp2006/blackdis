package main

import (
	"fmt"
	"io"
	"log"
	"runtime"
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
		record := []string{"SET", args[1], args[2]}
		if !expiry.IsZero() {
			record = append(record, "PXAT", strconv.FormatInt(expiry.UnixMilli(), 10))
		}
		s.writeMu.Lock()
		s.store.Set(args[1], args[2], expiry)
		err := s.aof.Append(record...)
		s.writeMu.Unlock()
		if err != nil {
			log.Print(err)
			return writeError(w, "failed to append to AOF")
		}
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
		s.writeMu.Lock()
		deleted := 0
		for _, key := range args[1:] {
			if s.store.Del(key) {
				deleted++
			}
		}
		var err error
		if deleted > 0 {
			err = s.aof.Append(append([]string{"DEL"}, args[1:]...)...)
		}
		s.writeMu.Unlock()
		if err != nil {
			log.Print(err)
			return writeError(w, "failed to append to AOF")
		}
		return writeInteger(w, int64(deleted))
	case "REWRITEAOF":
		if len(args) != 1 {
			return writeError(w, "wrong number of arguments for 'rewriteaof'")
		}
		s.writeMu.Lock()
		err := s.aof.Rewrite(s.store)
		s.writeMu.Unlock()
		if err != nil {
			log.Print(err)
			return writeError(w, "failed to rewrite AOF")
		}
		return writeSimpleString(w, "OK")
	case "FLUSHALL":
		if len(args) != 1 {
			return writeError(w, "wrong number of arguments for 'flushall'")
		}
		s.writeMu.Lock()
		s.store.Clear()
		err := s.aof.Clear()
		s.writeMu.Unlock()
		if err != nil {
			log.Print(err)
			return writeError(w, "failed to clear AOF")
		}
		return writeSimpleString(w, "OK")
	case "INFO":
		if len(args) != 1 {
			return writeError(w, "wrong number of arguments for 'info'")
		}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		info := fmt.Sprintf("connected_clients: %d\ntotal_commands_processed: %d\nkeys: %d\nstore_memory: %d bytes\nheap_memory: %d bytes\n", s.connected.Load(), s.processed.Load(), s.store.Len(), s.store.UsedMemory(), m.Alloc)
		return writeBulkString(w, info)
	default:
		return writeError(w, "unknown command")
	}
}
