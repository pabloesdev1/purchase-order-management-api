package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"purchase-order-management-api/config"
	"purchase-order-management-api/internal/core/application/usecases"
	"purchase-order-management-api/internal/infrastructure/postgres"
	"purchase-order-management-api/internal/infrastructure/redis"
	httpPresentation "purchase-order-management-api/internal/presentation/http"
	"purchase-order-management-api/internal/presentation/http/handlers"

	"github.com/google/uuid"
)

// uuidGenerator implementa ports.IDGenerator
type uuidGenerator struct{}

func (g *uuidGenerator) NewUUID() string {
	return uuid.NewString()
}

func (g *uuidGenerator) NewOrderNumber() string {
	return fmt.Sprintf("PO-%d", time.Now().UnixNano()/1e6)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. Cargar configuración
	cfg := config.Load()

	// 2. Conectar infraestructura (Postgres y Redis)
	pgPool, err := postgres.NewPostgresPool(ctx, cfg.PostgresURL)
	if err != nil {
		log.Fatalf("postgres init error: %v", err)
	}
	defer pgPool.Close()

	redisClient, err := redis.NewRedisClient(ctx, cfg.RedisAddr, cfg.RedisPass)
	if err != nil {
		log.Fatalf("redis init error: %v", err)
	}
	defer redisClient.Close()

	// Instancia adaptadores
	orderRepo := postgres.NewOrderRepository(pgPool)
	orderCache := redis.NewOrderCache(redisClient)
	idGen := &uuidGenerator{}

	// Instancia casos de uso
	createUC := usecases.NewCreateOrderUseCase(orderRepo, orderCache, idGen)
	statusUC := usecases.NewChangeOrderStatusUseCase(orderRepo, orderCache)

	// Instancia handlers y router
	orderHandler := handlers.NewOrderHandler(createUC, statusUC, orderRepo, orderCache)
	router := httpPresentation.NewRouter(orderHandler)

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Arranca servidor en goroutine y escuchar señales de apagado limpio
	go func() {
		log.Printf("Servidor corriendo en http://localhost:%s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Apagando servidor de forma segura...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("error en graceful shutdown: %v", err)
	}
	log.Println("Servidor detenido correctamente.")
}
