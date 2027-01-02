package main

import (
	"bufio"
	"context"
	"errors"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

type Server struct {
	store     *KVStore
	aof       *AOF
	writeMu   sync.Mutex
	connected atomic.Int64 // clients right now
	processed atomic.Int64 // commands since startup
}

func NewServer(store *KVStore, aof *AOF) *Server {
	return &Server{store: store, aof: aof}
}

// handleConnection reads RESP commands from conn and dispatches them until an error or EOF occurs.
func (s *Server) handleConnection(ctx context.Context, conn net.Conn) {
	s.connected.Add(1)
	defer s.connected.Add(-1)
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
		s.processed.Add(1)
		if err := s.handleCommand(conn, args); err != nil {
			log.Print(err)
			return
		}
	}
}

func (s *Server) syncAOF(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return // Serve does the final sync
		case <-ticker.C:
			s.writeMu.Lock()
			if err := s.aof.file.Sync(); err != nil {
				log.Print(err)
			}
			s.writeMu.Unlock()
		}
	}
}

// Serve accepts connections from ln until ctx is cancelled, waits for active
// connections to finish (up to 3s), and syncs/closes the AOF file.
func (s *Server) Serve(ctx context.Context, ln net.Listener) {
	go s.syncAOF(ctx)
	stop := context.AfterFunc(ctx, func() {
		ln.Close()
	})
	defer stop()

	var wg sync.WaitGroup
	for {
		conn, err := ln.Accept()
		if errors.Is(err, net.ErrClosed) {
			break
		}
		if err != nil {
			log.Print(err)
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.handleConnection(ctx, conn)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		log.Print("Timeout waiting for connections to finish")
	}

	if s.aof != nil {
		s.writeMu.Lock()
		if err := s.aof.file.Sync(); err != nil {
			log.Print(err)
		}
		s.aof.file.Close()
		s.writeMu.Unlock()
	}
}
