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
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Fatal("network close: ", err)
	}
	slog.Info("address", conn.RemoteAddr().String())
	defer func() { _ = conn.Close() }()

	go receiveMessage(conn)

	reader := bufio.NewReader(os.Stdin)

	for {
		message, _ := reader.ReadString('\n')
		_, _ = conn.Write([]byte(message + "\n"))
	}

}

func receiveMessage(conn net.Conn) {
	for {
		message, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			slog.Error(err.Error())
			return
		}
		fmt.Printf("SERVER: %s\n", message)
	}
}
