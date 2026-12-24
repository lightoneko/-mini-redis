package main

import (
	"context"
	"errors"
	"log"
	"mini-redis/internal/command"
	"mini-redis/internal/server"
	store "mini-redis/internal/store"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pprofAddr := os.Getenv("PPROF_ADDR")
	if pprofAddr != "" {
		runtime.SetMutexProfileFraction(1)
		go func() {
			err := http.ListenAndServe(pprofAddr, nil)
			if err != nil {
				log.Printf("pprof error : %v", err)
			}
		}()
	}

	st := store.NewShardedStore()
	st.StartActiveExpire(100 * time.Millisecond)
	router := command.NewRouter(st)

	srv := server.NewServer(":6380", router.Execute)
	srv.IdleTimeout = 5 * time.Minute

	log.Printf("mini-redis listening on :6380")

	errCh := make(chan error, 1)

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			if !errors.Is(err, server.ErrServerClosed) {
				errCh <- err
				return
			}
		}
	}()

	select {
	case err := <-errCh:
		{
			log.Fatalf("Server shutdown with error , ERROR %s", err)
		}
	case <-ctx.Done():
		{
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer shutdownCancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				shutdownCancel()
				log.Fatalf("server shutdown failed: %v", err)
			}
			st.Close()

			log.Printf("server stopped gracefully %s", ctx.Err())
		}
	}
}
