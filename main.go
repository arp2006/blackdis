package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	kv := NewKVStore()

	aof, err := OpenAOF("blackdis.aof")
	if err != nil {
		log.Fatal(err)
	}
	if err := aof.Load(kv); err != nil {
		log.Fatal(err)
	}
	if err := aof.Rewrite(kv); err != nil {
		log.Fatal(err)
	}
	kv.StartCleaner(time.Second)

	ln, err := net.Listen("tcp", "127.0.0.1:6379")
	if err != nil {
		log.Fatal(err)
	}
	// defer ln.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	context.AfterFunc(ctx, func() {
		stop()
		ln.Close()
	})

	server := NewServer(kv, aof)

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
			server.handleConnection(ctx, conn)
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

	server.writeMu.Lock()
	if err := aof.file.Sync(); err != nil {
		log.Print(err)
	}
	aof.file.Close()
}
