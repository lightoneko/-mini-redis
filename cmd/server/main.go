package main

import (
	"log"
	"mini-redis/internal/command"
	"mini-redis/internal/server"
	store "mini-redis/internal/store"
)

func main() {
	st := store.NewSingleMapStore()
	router := command.NewRouter(st)

	srv := server.NewServer(":6380", router.Execute)

	log.Printf("mini-redis listening on :6380")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
