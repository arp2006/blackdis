package main

import (
	"log"
	"net"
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
	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			log.Print(err)
			return
		}
		log.Printf("Received: %q", string(buf[:n]))

		_, err = conn.Write([]byte("+PONG\r\n"))
		if err != nil {
			log.Print(err)
			return
		}
	}
}
