package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"wb-l0/internal/cache"
	"wb-l0/internal/database"
	"wb-l0/internal/handlers"
	"wb-l0/internal/nats"
)

func main() {
	log.Println("Starting WB L0 Service...")

	dbURL := getEnv("DATABASE_URL", "postgres://wbuser:wbpass@localhost:5488/wborders?sslmode=disable")
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to PostgreSQL")

	repo := database.New(pool)

	orderCache := cache.New()

	log.Println("Restoring cache from database...")
	orders, err := repo.GetAllOrders(context.Background())
	if err != nil {
		log.Printf("WARNING: Failed to restore cache: %v", err)
	} else {
		orderCache.Restore(orders)
		log.Printf("Cache restored: %d orders loaded", orderCache.Size())
	}

	natsConfig := nats.Config{
		ClusterID: getEnv("NATS_CLUSTER_ID", "wb-cluster"),
		ClientID:  getEnv("NATS_CLIENT_ID", "wb-service-1"),
		URL:       getEnv("NATS_URL", "nats://localhost:4222"),
		Subject:   getEnv("NATS_SUBJECT", "orders"),
	}

	subscriber, err := nats.New(natsConfig, orderCache, repo)
	if err != nil {
		log.Fatalf("Failed to create NATS subscriber: %v", err)
	}
	defer subscriber.Close()

	if err := subscriber.Subscribe(natsConfig.Subject); err != nil {
		log.Fatalf("Failed to subscribe to NATS: %v", err)
	}
	log.Printf("Subscribed to NATS subject: %s", natsConfig.Subject)

	handler := handlers.New(orderCache)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/", handler.IndexPage)
	r.Get("/health", handler.HealthCheck)
	r.Get("/stats", handler.Stats)
	r.Get("/api/orders/{id}", handler.GetOrder)

	fileServer := http.FileServer(http.Dir("./web/static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	port := getEnv("PORT", "8080")
	server := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		log.Printf("HTTP server started on port %s", port)
		log.Printf("Open http://localhost:%s in your browser", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped gracefully")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
