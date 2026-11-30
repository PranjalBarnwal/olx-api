package main

import (
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
	"time"

	"github.com/pranjalbarnwal/olx-api/internal/config"
	"github.com/pranjalbarnwal/olx-api/internal/db"
	"github.com/pranjalbarnwal/olx-api/internal/handlers"
)

func main() {

	cfg := config.MustLoad()

	level := slog.LevelInfo

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))

	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		logger.Error("main.db.connect", "err", err)
		os.Exit(1)
	}

	lh := handlers.NewListingHandler(db, logger)

	logger.Info("Database is connected")
	logger.Info("OLX server starting...")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.GetListings)
	mux.HandleFunc("DELETE /listing/{id}", lh.DeleteListing)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	logger.Info("Server running", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
}
