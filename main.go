package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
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

	server := NewServer(kv, aof)
	server.Serve(ctx, ln)
}
