package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"server/internal/database"
	"server/internal/handler"
	"server/internal/repository"
	"server/internal/service"
	"server/internal/tracing"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {
	//      ========== Logger Setup ==========
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	//			========== Environment Variables ==========
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "go_user")
	dbPass := getEnv("DB_PASSWORD", "my_toshka")
	dbName := getEnv("DB_NAME", "go_db")

	redisAddr := getEnv("REDIS_ADDR", "127.0.0.1:6379")

	//      ========== OpenTelemetry Setup ==========
	tp, err := tracing.InitTracer("user-api")
	if err != nil {
		log.Fatalf("Failed to initialize tracer: %v", err)
	}
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			log.Printf("Error shutting down tracer: %v", err)
		}
	}()

	//      ========== Database Connection ==========
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		dbUser, dbPass, dbHost, dbPort, dbName)

	pool, err := database.Connect(dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	rdb, err := database.NewRedisConnection(redisAddr)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer rdb.Close()

	// 			  ========== Dependency Injection ==========
	userRepo := repository.NewUserRepo(pool)
	userService := service.NewUserService(userRepo, rdb)
	userHandler := handler.NewUserHandler(userService)

	// 				========== Router Setup ==========
	r := gin.Default()
r.Use(otelgin.Middleware("user-api"))
	r.POST("/users", userHandler.CreateUser)
	r.GET("/users/:id", userHandler.GetUser)
	r.PUT("/users/:id", userHandler.UpdateUser)
	r.DELETE("/users/:id", userHandler.DeleteUser)

	r.GET("/favicon.ico", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	// 			  ========== Start Server with Graceful Shutdown ==========
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r.Handler(),
	}

	go func() {
		log.Println("Server starting on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Printf("Shutdown server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = srv.Shutdown(ctx); err != nil {
		log.Println("Server Shutdown:", err)
	}
	log.Println("Server exiting")

	rdb.Close()
	pool.Close()
	log.Println("postgres & rdb exited properly")
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
