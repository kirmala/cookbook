package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"log/slog"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"

	"github.com/example/cookbook-backend/internal/repo"
	"github.com/example/cookbook-backend/internal/transport/http/handlers"
	"github.com/example/cookbook-backend/internal/usecase"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))
	ctx := context.Background()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://cookbook:cookbook@localhost:5432/cookbook?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		logger.Error("failed to open db", "err", err)
		log.Fatal(err)
	}
	defer db.Close()

	// wait for db
	for i := 0; i < 10; i++ {
		if err := db.PingContext(ctx); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	r := chi.NewRouter()

	// simple CORS middleware to allow frontend dev server or nginx static to call API
	// allow origins in development; for production tighten this to allowed origins
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if req.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, req)
		})
	})

	err = repo.RunMigrations(db)
	if err != nil {
		logger.Error("failed to run migrations", "err", err)
		log.Fatal(err)
	}
	productRepo := repo.NewProductRepo(db)
	dishRepo := repo.NewDishRepo(db)

	uc := usecase.NewUsecase(productRepo, dishRepo, logger)

	handlers.RegisterRoutes(r, uc, logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)

	logger.Info("starting server", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Error("server error", "err", err)
	}
}
