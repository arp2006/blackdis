package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
)

func main() {
	ln, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		args, err := read(r)
		if err != nil {
			log.Print(err)
			return
		}
		log.Printf("Received: %q", args)

		if err := handleCommand(conn, args); err != nil {
			log.Print(err)
			return
		}
	}
}

func read(r *bufio.Reader) ([]string, error) {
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

func handleCommand(conn net.Conn, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("no command provided")
	}
	cmd := strings.ToUpper(args[0])
	switch cmd {
	case "PING":
		if len(args) == 1 {
			_, err := conn.Write([]byte("+PONG\r\n"))
			return err
		}
		if len(args) == 2 {
			_, err := fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(args[1]), args[1])
			return err
		}
		_, err := conn.Write([]byte("-ERR wrong number of arguments for 'ping'\r\n"))
		return err

	case "ECHO":
		if len(args) != 2 {
			_, err := conn.Write([]byte("-ERR wrong number of arguments for 'echo'\r\n"))
			return err
		}
		_, err := fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(args[1]), args[1])
		return err
	default:
		_, err := conn.Write([]byte("-ERR unknown command\r\n"))
		return err
	}
}
