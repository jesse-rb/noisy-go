package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jesse-rb/noisy-go/services/noisy"
	"github.com/jesse-rb/noisy-go/services/web"
)

func main() {
	sNoisy := noisy.NewService()
	hNoisy := noisy.NewHTTPHandler(sNoisy)
	smNoisy := noisy.NewServeMux(hNoisy)

	smWeb := web.NewServeMux()

	// Register http services
	sm := http.NewServeMux()
	sm.Handle("/api/noisy/", http.StripPrefix("/api/noisy", smNoisy))
	sm.Handle("/", smWeb)

	// Create new server
	port := "8080"
	s := &http.Server{
		Addr:         ":" + port,
		Handler:      sm,
		IdleTimeout:  120 * time.Second,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
	}

	// Start server in a gorotine as it will halt forever
	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("failed to listen and serve", err)
		}
	}()

	// Listen for interupt or kill os signals and shutdown gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT)
	signal.Notify(sigChan, syscall.SIGTERM)

	sig := <-sigChan
	log.Println("shutting down", sig)

	// 30 seconds to shutdown gracefully
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()

	if err := s.Shutdown(ctx); err != nil {
		log.Println("server failed to shutdown")
	}

	log.Println("server shutdown properly")
}
