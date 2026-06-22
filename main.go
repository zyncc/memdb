package main

import (
	"fmt"
	"net"

	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	sugar := logger.Sugar()

	lis, err := net.Listen("tcp", "localhost:6379")
	if err != nil {
		sugar.Fatalf("Failed to create TCP Listener on port :6379, %s", err.Error())
	}
	sugar.Infof("TCP Listener created on port :6379")

	for {
		conn, err := lis.Accept()
		if err != nil {
			sugar.Errorf("Failed to accept incoming connection, %s", err.Error())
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
			return
		}
		fmt.Printf("received: %q\n", buf[:n])
		_, _ = conn.Write(buf[:n])
	}
}
