package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/irfanekon/snippy/internal/handler"
	"github.com/irfanekon/snippy/internal/service"
	"github.com/irfanekon/snippy/internal/store"
	"github.com/irfanekon/snippy/pkg/config"
)

func main() {
	cfg := config.Load()

	db, err := store.NewPostgresStore(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	var pasteStore store.PasteStoreInterface = store.NewPasteStore(db)

	rdb, err := store.NewRedisClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Printf("warning: failed to connect to redis, using DB only: %v", err)
	} else {
		defer rdb.Close()
		pasteStore = store.NewCachedPasteStore(pasteStore, rdb, cfg.CacheTTL)
		log.Println("redis cache enabled")
	}

	pasteService := service.NewPasteService(pasteStore)
	pasteHandler := handler.NewPasteHandler(pasteService)
	pasteHandler.SetConfig(cfg)

	webHandler := handler.NewWebHandler(pasteService)
	webHandler.SetConfig(cfg)

	mux := http.NewServeMux()
	pasteHandler.RegisterRoutes(mux)
	webHandler.RegisterRoutes(mux)

	rateLimiter := handler.NewRateLimiter(10, 20)
	handlerWithRateLimit := rateLimiter.Middleware(mux)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handlerWithRateLimit,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server starting on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
	log.Println("server exited")
}
