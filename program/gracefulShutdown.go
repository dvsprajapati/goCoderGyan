package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	// HTTP server with simple handler
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, server is running\n"))
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Root context for whole app
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	// Background worker
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Println("Worker stopped ✅")
				return
			case <-ticker.C:
				log.Println("Worker running...")
			}
		}
	}()

	// Start HTTP server
	go func() {
		log.Println("Server started on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Println("Server error:", err) // do NOT use log.Fatal
			cancel()                          // stop app if server crashes
		}
	}()

	// Wait for OS signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	signal.Stop(stop)

	log.Println("Shutdown signal received...")

	// Cancel root context → stop workers
	cancel()

	// Graceful HTTP shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Println("Graceful shutdown failed:", err)
	}

	// Wait for worker goroutines
	wg.Wait()

	log.Println("Graceful shutdown completed ✅")
}
