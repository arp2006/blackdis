package main

import (
	"log"
	"net"
	"time"
)

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:6379")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	server := NewServer(NewKVStore())
	server.store.StartCleaner(time.Second)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go server.handleConnection(conn)
	}
}
