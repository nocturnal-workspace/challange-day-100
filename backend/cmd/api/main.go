package main

import (
	"log"
	"net"
	"net/http"
	"time"

	"github.com/nocturnal-workspace/challange-day-100/backend/internal/core/fitness"
	"github.com/nocturnal-workspace/challange-day-100/backend/internal/modules/ibadah"
	"github.com/nocturnal-workspace/challange-day-100/backend/pkg/config"
	"github.com/nocturnal-workspace/challange-day-100/backend/pkg/response"
)

func main() {
	cfg := config.Load()
	flags := ibadah.NewFlags(cfg.IbadahEnabledByDefault)
	fitnessHandler := fitness.NewHandler(
		fitness.NewService(fitness.MockRepository{}),
		flags,
	)
	ibadahHandler := ibadah.NewHandler(flags)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		response.JSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"time":   time.Now().UTC().Format(time.RFC3339),
		})
	})
	mux.HandleFunc("GET /api/v1/logs/daily", fitnessHandler.DailyLog)
	mux.HandleFunc("PUT /api/v1/users/{userID}/modules/ibadah", ibadahHandler.SetUserFlag)

	server := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("fitness API listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
