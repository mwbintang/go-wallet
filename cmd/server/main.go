package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"go-wallet/internal/config"
	"go-wallet/internal/database"
	"go-wallet/internal/modules/wallet"
	"go-wallet/internal/repositories"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func main() {
	cfg := config.Load()

	if len(os.Args) > 1 {
		switch os.Args[1] {

		case "seed":
			db, err := database.NewPostgresDB(cfg)
			if err != nil {
				log.Fatal(err)
			}
			defer db.Close()

			database.RunSeed(db)
			return

		case "migrate":
			if len(os.Args) < 3 {
				log.Fatal("Specify migrate command: up | down")
			}

			switch os.Args[2] {
			case "up":
				database.MigrateUp(cfg.DatabaseURL)
			case "down":
				database.MigrateDown(cfg.DatabaseURL)
			default:
				log.Fatal("Unknown migrate option: use up | down")
			}
			return
		}
	}

	startServer(cfg)
}

func startServer(cfg *config.Config) {
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	// ------------------------
	// Health Check
	// ------------------------
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(HealthResponse{
				Status: "database unavailable",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(HealthResponse{
			Status: "ok",
		})
	})

	r.Route("/api/v1", func(r chi.Router) {
		walletRepo := repositories.NewWalletRepository(db)
		transactionRepo := repositories.NewTransactionRepository()

		walletService := wallet.NewService(db, walletRepo, transactionRepo)
		walletHandler := wallet.NewHandler(walletService)

		wallet.RegisterRoutes(r, walletHandler)
	})

	log.Printf("server running on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
