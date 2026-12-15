package main

import (
	"log"
	"mini-redis/internal/resp"
	"mini-redis/internal/server"
	"strings"
)

func handleCommand(args [][]byte) resp.Value {
	if len(args) == 0 {
		return resp.Value{Type: resp.Error, Bulk: []byte("ERR empty command")}
	}

	cmd := strings.ToUpper(string(args[0]))

	switch cmd {
	case "PING":
		if len(args) == 1 {
			return resp.Value{Type: resp.SimpleString, Bulk: []byte("PONG")}
		} else if len(args) == 2 {
			return resp.Value{Type: resp.BulkString, Bulk: args[1]}
		} else {
			return resp.Value{Type: resp.Error, Bulk: []byte("ERR command wrong number of arguments")}
		}
	case "ECHO":
		if len(args) == 2 {
			return resp.Value{Type: resp.BulkString, Bulk: args[1]}
		} else {
			return resp.Value{Type: resp.Error, Bulk: []byte("ERR command wrong number of arguments")}
		}
	case "COMMAND":
		return resp.Value{Type: resp.Array}
	case "CLIENT":
		return resp.Value{Type: resp.SimpleString, Bulk: []byte("OK")}
	default:
		return resp.Value{Type: resp.Error, Bulk: []byte("ERR unknown command")}
	}
}

func main() {
	srv := server.NewServer(":6380", handleCommand)

	log.Printf("mini-redis listening on :6380")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
