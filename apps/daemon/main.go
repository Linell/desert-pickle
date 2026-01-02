package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/inngest/inngestgo"

	"desert-pickle/config"
	"desert-pickle/functions"
	"desert-pickle/internal/app"
	"desert-pickle/internal/files"
	"desert-pickle/internal/store"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", os.Getenv("DESERT_PICKLE_CONFIG"), "path to config file")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Initialize logging based on config
	var logLevel slog.Level
	switch cfg.LogLevel() {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(log)

	slog.Info("configuration loaded",
		"database", cfg.Database.Path,
		"attachments", cfg.Attachments.Directory,
		"server", cfg.Server.Address,
		"app_id", cfg.Inngest.AppID,
		"dev_mode", cfg.DevMode(),
		"sync_cron", cfg.Sync.Cron,
	)

	// Initialize database
	db, err := store.Open(cfg.Database.Path)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("database initialized", "path", cfg.Database.Path)

	// Initialize file store for attachments
	fileStore, err := files.NewStore(cfg.Attachments.Directory)
	if err != nil {
		slog.Error("failed to create file store", "error", err)
		os.Exit(1)
	}
	slog.Info("file store initialized", "path", cfg.Attachments.Directory)

	// Create Inngest client
	client, err := inngestgo.NewClient(inngestgo.ClientOpts{
		AppID:  cfg.Inngest.AppID,
		Logger: log,
		Dev:    inngestgo.BoolPtr(cfg.DevMode()),
	})
	if err != nil {
		slog.Error("failed to create inngest client", "error", err)
		os.Exit(1)
	}

	// Create application container with dependencies
	application := app.New(cfg, db, fileStore, client)

	// Register Inngest functions
	functions.RegisterSync(application)
	functions.RegisterWriteHandlers(application)

	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":    "ok",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.Handle("/api/inngest", client.Serve())

	// Create server for graceful shutdown
	srv := &http.Server{
		Addr:    cfg.Server.Address,
		Handler: mux,
	}

	// Handle shutdown signals
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start server in goroutine
	go func() {
		slog.Info("starting daemon", "addr", cfg.Server.Address, "inngest_path", "/api/inngest")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	slog.Info("shutting down...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "error", err)
	}

	// Note: db.Close() is deferred at the top
	slog.Info("shutdown complete")
}
