package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	defer listener.Close()
	if tcpAddr, ok := listener.Addr().(*net.TCPAddr); ok {
		ip := tcpAddr.IP
		port := tcpAddr.Port
		fmt.Println("TCP Server listening on %s", ip, port)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Printf("Client connected: %s\n", conn.RemoteAddr().String())

	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("error reading from client: %v", err)
			}
			break
		}

		_, err = conn.Write(buf[:n])
		if err != nil {
			log.Printf("Error writing to client: %v", err)
			break
		}
	}

	fmt.Printf("Client disconnected: %s\n", conn.RemoteAddr().String())
}
