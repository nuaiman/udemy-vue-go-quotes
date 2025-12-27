package main

import (
	"backend/internal/config"
	"backend/internal/db"
	"backend/internal/routes"
	"backend/internal/utils"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Load config
	cfg := config.MustLoad()
	utils.InitJwtKey(cfg.JWTKey)

	// Load & defer Database
	db.InitDB()
	defer db.CloseDB()

	// Setup router & pass to routes
	router := routes.RegisterRoutes()

	// Setup server
	server := &http.Server{
		Addr:    cfg.HTTPServer.Address,
		Handler: router,
	}

	slog.Info("Server starting", slog.String("address", cfg.HTTPServer.Address))

	// Signal channel for graceful shutdown
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalCh)

	// Start server in a goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", slog.String("error", err.Error()))
		}
	}()

	// Wait for termination signal
	<-signalCh

	// Graceful shutdown with timeout
	slog.Info("Server shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server gracefully", slog.String("error", err.Error()))
	} else {
		slog.Info("Server shutdown successful")
	}
}

// go run ./cmd/api -config config/dev.yaml

// go get -u github.com/ilyakaznacheev/cleanenv
// go get github.com/golang-jwt/jwt/v5
// go get modernc.org/sqlite
// go get -u github.com/gin-gonic/gin
// go get golang.org/x/crypto/bcrypt
// go get -u github.com/gin-contrib/cors
