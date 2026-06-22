package main

import (
	"fmt"
	"net"
	"strings"

	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	store := NewStore(logger)

	lis, err := net.Listen("tcp", "localhost:6379")
	if err != nil {
		logger.Fatal("Failed to create TCP Listener on port :6379", zap.Error(err))
	}
	logger.Info("TCP Listener created on port :6379")

	for {
		conn, err := lis.Accept()
		if err != nil {
			logger.Error("Failed to accept incoming connection", zap.Error(err))
		}

		go handleConnection(conn, store)
	}
}

func handleConnection(conn net.Conn, store *Store) {
	defer conn.Close()
	reader := NewRESPReader(conn)
	writer := NewRESPWriter(conn)

	store.logger.Info("new client connected")

	for {
		val, err := reader.Read()
		if err != nil {
			store.logger.Info("client disconnected")
			return
		}
		if val.typ != '*' || len(val.array) == 0 {
			writer.WriteError("expected array")
			continue
		}

		cmd := strings.ToUpper(val.array[0].str)
		args := val.array[1:]

		handleCommand(writer, cmd, args, store)
	}
}

func handleCommand(w *RESPWriter, cmd string, args []Value, s *Store) {
	switch cmd {
	case "PING":
		s.Ping(w)
	case "ECHO":
		s.Echo(w, args)
	case "SET":
		s.Set(w, args)
	case "GET":
		s.Get(w, args)
	case "DEL":
		s.Del(w, args)
	default:
		w.WriteError(fmt.Sprintf("unknown command '%s'", cmd))
	}
}
