package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {

	if os.Args[1] == "server" {
		startServer()
	} else {
		clientConnect()
	}

}

func startServer() {
	fmt.Println("Server is waiting for connection")
	ln, _ := net.Listen("tcp", ":1234")
	conn, _ := ln.Accept() // Block until can

	// Read from client
	stream_rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	header, _ := stream_rw.ReadByte()
	data, _ := stream_rw.Peek(int(header))
	stream_rw.Discard(int(header))

	fmt.Printf("Reiceive from client: %s\n", data)

	// Send to client
	stream_rw.WriteByte(byte(len(data)))
	stream_rw.WriteString(string(data))
	stream_rw.Flush()

	conn.Close()

}

func clientConnect() {
	// Error if port not bind
	conn, _ := net.Dial("tcp", ":1234")

	var stream_r = bufio.NewReader(os.Stdin)
	line, err := stream_r.ReadString('\n')

	if err != nil {
		return
	}

	// Send to server
	fmt.Printf("Send to server: %s\n", line)
	stream_w := bufio.NewWriter(conn)
	// We will use prefix-length format to help us debugging easier
	stream_w.WriteByte(byte(len(line)))
	stream_w.WriteString(line)
	stream_w.Flush()

	// Read from server
	stream_r = bufio.NewReader(conn)
	header, _ := stream_r.ReadByte()
	data, _ := stream_r.Peek(int(header))
	stream_r.Discard(int(header))

	fmt.Printf("Receive from server: %s\n", data)

	conn.Close()
}
