package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wallet-api/internal/config"
	"wallet-api/internal/db"
	api "wallet-api/internal/http"
	"wallet-api/internal/worker"
)

func main() {
	cfg := config.MustLoad()

	database := db.MustConnect(cfg)
	if err := db.RunMigrations(cfg); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}

	// HTTP server
	router := api.NewRouter(cfg, database)
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Background transfer worker
	workerCtx, workerCancel := context.WithCancel(context.Background())
	go worker.StartTransferWorker(workerCtx, cfg, database)

	go func() {
		log.Printf("HTTP listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	workerCancel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("bye")
}
