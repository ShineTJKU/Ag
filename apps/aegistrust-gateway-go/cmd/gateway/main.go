package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"aegisdrive/aegistrust-gateway/internal/config"
	"aegisdrive/aegistrust-gateway/internal/journal"
	"aegisdrive/aegistrust-gateway/internal/service"
)

func main() {
	cfg := config.Load(os.Getenv)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	j, err := journal.Open(ctx, cfg.DatabasePath)
	if err != nil {
		log.Printf("gateway foundation blocked: %v", err)
		return
	}
	defer j.Close()
	g, err := service.New(cfg, j)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: cfg.ListenAddr, Handler: g.Handler()}
	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()
	log.Printf("aegistrust gateway v2 listening on %s", cfg.ListenAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
