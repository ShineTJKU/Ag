package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/vehicle-ingress-go/internal/bus"
	"aegisdrive/vehicle-ingress-go/internal/config"
	"aegisdrive/vehicle-ingress-go/internal/ingress"
	"aegisdrive/vehicle-ingress-go/internal/registry"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel()}))

	var store registry.Store
	var db *sql.DB
	if cfg.DatabaseDSN != "" {
		var err error
		db, err = sql.Open("mysql", cfg.DatabaseDSN)
		if err != nil {
			logger.Error("open database", "error", err)
			os.Exit(1)
		}
		db.SetMaxOpenConns(cfg.DBMaxOpenConns)
		db.SetMaxIdleConns(cfg.DBMaxIdleConns)
		db.SetConnMaxLifetime(5 * time.Minute)
		if err := db.Ping(); err != nil {
			logger.Error("ping database", "error", err)
			os.Exit(1)
		}
		defer db.Close()
		store = registry.NewMySQLStore(db, cfg.DefaultAuthScopes, cfg.DefaultHMACSecret)
	} else {
		staticStore, err := registry.LoadStaticStore(cfg.StaticRegistryPath, cfg.StaticRegistryJSON, cfg.DefaultAuthScopes, cfg.DefaultHMACSecret)
		if err != nil {
			logger.Error("load static registry", "error", err)
			os.Exit(1)
		}
		store = staticStore
	}

	messageBus, err := buildBus(cfg)
	if err != nil {
		logger.Error("initialize message bus", "error", err)
		os.Exit(1)
	}
	defer messageBus.Close()

	handler := ingress.NewServer(cfg, store, messageBus, logger)
	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("vehicle ingress listening", "addr", server.Addr, "bus_mode", cfg.MessageBusMode)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("vehicle ingress stopped")
}

func buildBus(cfg config.Config) (bus.MessageBus, error) {
	if cfg.MessageBusMode == "memory" {
		return bus.NewMemoryBus(), nil
	}
	return bus.NewRedisStreamsBus(cfg.RedisURL, cfg.RedisDialTimeout)
}
