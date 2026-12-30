package main

import (
	"log"
	"net"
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
	defer ln.Close()

	server := NewServer(kv, aof)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go server.handleConnection(conn)
	}
}
