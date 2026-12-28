package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
)

// readCommand parses a single RESP array of bulk strings from r.
func readCommand(r *bufio.Reader) ([]string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(line, "*") {
		return nil, fmt.Errorf("expected '*', got %q", line)
	}
	count, err := strconv.Atoi(strings.TrimSuffix(line[1:], "\r\n"))
	if err != nil || count < 1 || count > 1024 {
		return nil, fmt.Errorf("bad array length %q", line)
	}

	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(line, "$") {
			return nil, fmt.Errorf("expected '$', got %q", line)
		}
		length, err := strconv.Atoi(strings.TrimSuffix(line[1:], "\r\n"))
		if err != nil || length < 0 || length > 1<<20 {
			return nil, fmt.Errorf("bad bulk length %q", line)
		}
		data := make([]byte, length+2)
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, err
		}
		args = append(args, string(data[:length]))
		log.Printf("Read argument: %q", args[len(args)-1])
	}
	return args, nil
}

func writeSimpleString(w io.Writer, s string) error {
	_, err := fmt.Fprintf(w, "+%s\r\n", s)
	return err
}

func writeBulkString(w io.Writer, s string) error {
	_, err := fmt.Fprintf(w, "$%d\r\n%s\r\n", len(s), s)
	return err
}

func writeError(w io.Writer, msg string) error {
	_, err := fmt.Fprintf(w, "-ERR %s\r\n", msg)
	return err
}

func writeNullBulkString(w io.Writer) error {
	_, err := fmt.Fprint(w, "$-1\r\n")
	return err
}

func writeInteger(w io.Writer, n int64) error {
	_, err := fmt.Fprintf(w, ":%d\r\n", n)
	return err
}
