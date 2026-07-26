package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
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
	store := make(map[string]int)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("error reading from client: %v", err)
			}
			break
		}
		//Parse the string here
		//SET x 5 DEL x GET x
		result := bytes.Fields(buf[:n])
		fmt.Println("cleaned buf: ", result)
		if len(result) < 2 || len(result) > 3 {
			log.Printf("Invalid command format")
		}

		key := string(result[1])

		log.Printf("Key received", key)
		switch string(result[0]) {
		case "SET":
			if len(result) != 3 {
				log.Printf("Invalid command format")
			}
			strValue := string(result[2])
			value, err := strconv.Atoi(strValue)
			if err != nil {
				log.Printf("Cannot convert number to int:%v", err)
			}
			fmt.Println("SET request")
			store[key] = value
			/*
				if _, ok := store[key]; !ok {
					store[key] = value
					fmt.Println("value saved:", value)
				} else {
					log.Printf("Value already present")
				}
			*/
		case "GET":
			if len(result) != 2 {
				log.Printf("Invalid command format")
				return
			}
			fmt.Println(store)
			if value, ok := store[key]; ok {
				result := make([]byte, 8)
				binary.BigEndian.PutUint64(result, uint64(value))
				response := strconv.Itoa(value) + "\n"
				fmt.Println("Number to be written", []byte(response))
				_, err = conn.Write([]byte(response))
				if err != nil {
					log.Printf("Error with writing result to client")
					return
				} else {
					fmt.Printf("get data sent")
				}
			} else {
				log.Printf("Key not present")
			}

			fmt.Println("GET request")
		case "DEL":
			fmt.Println("DEL request")
			if _, ok := store[key]; !ok {
				log.Printf("DEL: Value,", key, "does not exist")
				return
			}
			delete(store, key)

		default:
			fmt.Println("Uknown")
		}
		if err != nil {
			log.Printf("Error writing to client: %v", err)
			break
		}
	}

	fmt.Printf("Client disconnected: %s\n", conn.RemoteAddr().String())
}
