package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"sync"
)

type Logger struct {
	FileName string
	Offset   uint64
	File     *os.File
}

type SafeStore struct {
	mu    sync.RWMutex
	store map[string]int
}

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
		return
	}
	defer listener.Close()
	if tcpAddr, ok := listener.Addr().(*net.TCPAddr); ok {
		ip := tcpAddr.IP
		port := tcpAddr.Port
		fmt.Println("TCP Server listening on %s", ip, port)
	}
	store := NewSafeStore() //make(map[string]int)
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			return
		}
		go handleConnection(conn, store)
	}
}

func NewSafeStore() *SafeStore {
	return &SafeStore{store: make(map[string]int)}
}

func (ss *SafeStore) Set(key string, val int) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.store[key] = val
}

func (ss *SafeStore) Get(key string) (int, bool) {
	ss.mu.RLock()
	defer ss.mu.RUnlock()
	val, exists := ss.store[key]
	return val, exists
}

func (ss *SafeStore) Del(key string) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	delete(ss.store, key)
}

func getLogger(name string) Logger {
	logger := Logger{FileName: name, Offset: 0}
	file, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		log.Fatal(err)
	}
	logger.File = file
	return logger
}

func (logger Logger) Write(data []byte) {
	if _, err := logger.File.Write(data); err != nil {
		log.Fatalf("failed to write to file: %s", err)
	}
	fmt.Println("Query logged")

}

func (logger Logger) Replay(store *SafeStore /*map[string]int*/) {
	file := logger.File
	scanner := bufio.NewScanner(file)
	fmt.Println("Replaying log")
	for scanner.Scan() {
		line := scanner.Bytes()
		fmt.Println(line)
		op, key, val, _ := deserialize(line)
		switch op {
		case "SET":
			store.Set(key, val) //store[key] = val
		case "DEL":
			store.Del(key) //delete(store, key)
		default:
			log.Fatalf("Uknown operation while replaying")
		}
		fmt.Println("Recovered:", op, key, val)
	}
}

func deserialize(buf []byte) (string, string, int, int) {
	result := bytes.Fields(buf)
	fmt.Println("cleaned buf: ", result)
	numFields := len(result)
	if numFields < 2 || numFields > 3 {
		log.Fatalf("Invalid command format")
	}

	op := string(result[0])
	key := string(result[1])
	var val int
	if op == "SET" {
		var err error
		val, err = strconv.Atoi(string(result[2]))
		if err != nil {
			log.Printf("Cannot convert number to int:%v", err)
		}
	}
	return op, key, val, numFields
}

func handleConnection(conn net.Conn, store *SafeStore /*map[string]int*/) {
	logger := getLogger("data.db")
	defer conn.Close()
	fmt.Printf("Client connected: %s\n", conn.RemoteAddr().String())

	buf := make([]byte, 1024)
	logger.Replay(store)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("error reading from client: %v", err)
			}
			break
		}
		//Parse the string here
		op, key, val, numFields := deserialize(buf[:n])
		switch op {
		case "SET":
			if numFields != 3 {
				log.Fatalf("Invalid command format")
			}
			logger.Write(buf[:n])

			store.Set(key, val) //store[key] = val
			fmt.Println("SET request: ", store)
		case "GET":
			if numFields != 2 {
				log.Fatalf("Invalid command format")
				return
			}
			fmt.Println(store)
			if value, ok := store.Get(key); /*store[key]*/ ok {
				result := make([]byte, 8)
				binary.BigEndian.PutUint64(result, uint64(value))
				response := strconv.Itoa(value) + "\n"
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
			if _, ok := store.Get(key); /*store[key]*/ !ok {
				log.Printf("DEL: Value,", key, "does not exist")
				return
			}
			logger.Write(buf[:n])
			store.Del(key) //delete(store, key)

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
