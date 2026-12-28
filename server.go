package main

import (
	"bufio"
	"log"
	"net"
)

type Server struct {
	store *KVStore
}

func NewServer(store *KVStore) *Server {
	return &Server{store: store}
}

// handleConnection reads RESP commands from conn and dispatches them until an error or EOF occurs.
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		args, err := readCommand(r)
		if err != nil {
			log.Print(err)
			return
		}
		log.Printf("Received: %q", args)

		if err := s.handleCommand(conn, args); err != nil {
			log.Print(err)
			return
		}
	}
}
