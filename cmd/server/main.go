package main

import (
	"context"
	"example.com/trailsteward/internal/config"
	"example.com/trailsteward/internal/httpapi"
	"example.com/trailsteward/internal/store"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	data := store.New()
	if cfg.SeedData {
		if err := store.Seed(context.Background(), data, time.Now()); err != nil {
			log.Fatal(err)
		}
	}
	server := &http.Server{Addr: cfg.Address, Handler: httpapi.NewServer(data).Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		log.Printf("trail-steward listening on %s", cfg.Address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
