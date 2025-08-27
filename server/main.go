package main

import (
	"bufio"
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
)

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	slog.Info("Listening on :8080")

	conn, err := ln.Accept()
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	go receiveMessage(conn)

	scanner := bufio.NewScanner(os.Stdin)

	for {
		scanner.Scan()
		msg := scanner.Text()
		if msg == "q" {
			break
		}
		sendMessage(conn, msg)
		fmt.Printf("Server> %s\n", msg)
	}
}

func receiveMessage(conn net.Conn) {
	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		if len(message) > 1 {
			fmt.Printf("Client> %s\n", message)
		}
	}
}

func sendMessage(conn net.Conn, message string) {
	_, _ = conn.Write([]byte(message + "\n"))
}
