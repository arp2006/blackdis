package main

import (
	"bufio"
	"context"
	"log"
	"net"
	"sync"
	"time"
)

type Server struct {
	store   *KVStore
	aof     *AOF
	writeMu sync.Mutex
}

func NewServer(store *KVStore, aof *AOF) *Server {
	return &Server{store: store, aof: aof}
}

// handleConnection reads RESP commands from conn and dispatches them until an error or EOF occurs.
func (s *Server) handleConnection(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() {
		conn.SetReadDeadline(time.Now()) // wake idle clients
	})
	defer stop()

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
