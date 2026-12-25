package main

import (
	"log"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatal(err)
		return
	}
	defer ln.Close()

	conn, err := ln.Accept()
	if err != nil {
		log.Print(err)
		return
	}
	defer conn.Close()

	buf := make([]byte, 1024)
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

/*
ln - server listen
conn - connection between client and server
buf - buffer to read data from connection
n - number of bytes read from connection
*/
