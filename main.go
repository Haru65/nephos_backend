package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"myapp/api"
	"myapp/auth"
	db_config "myapp/config"
	"myapp/demo"
	model "myapp/models"
	"myapp/repository"

	service "myapp/service"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()
	router := gin.Default()

	// Initialize database connection
	pool, err := db_config.DBConnection(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := model.CreateSchema(pool); err != nil {
		log.Fatal(err)
	}
	if err := auth.BootstrapAdmin(ctx, pool); err != nil {
		log.Fatal("Admin bootstrap failed: ", err)
	}
	if os.Getenv("SEED_DEMO_DATA") == "true" {
		if err := demo.Seed(ctx, pool); err != nil {
			log.Fatal("Demo data seed failed: ", err)
		}
		log.Printf("Demo clients seeded (client1..client7@demo.nephos.local)")
	}

	// Create the Redis dependency chain in order:
	// redisClient -> redisRepo -> telemetryService
	redisClient, err := db_config.RedisConnection(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer redisClient.Close()

	redisRepo := repository.NewRedisRepository(redisClient)
	telemetryService := service.NewTelemetryService(redisRepo, pool)

	// Initialize MQTT connection.
	mqttClient, err := service.StartMqtt(ctx)
	if err != nil {
		log.Fatal("MQTT connection failed:", err)
	}

	defer mqttClient.Disconnect(250)

	// Start processing incoming messages
	go func() {
		if err := service.Payloadhandler(ctx, mqttClient, telemetryService); err != nil {
			log.Println("Payload handler error:", err)
		}
	}()
	// Initialize authentication
	authRepository := auth.NewRepository(pool)
	authService := auth.NewService(authRepository)
	authHandler := auth.NewHandler(authService)

	router.GET("/healthz", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.POST("/api/v1/auth/register", authHandler.Register)
	router.POST("/api/v1/auth/login", authHandler.Login)

	protected := router.Group("/api/v1")
	protected.Use(auth.Middleware())
	protected.GET("/me", authHandler.Me)
	protected.POST("/auth/refresh", authHandler.Refresh)

	apiHandler := api.NewHandler(pool)
	apiHandler.RegisterRoutes(protected)
	platformHandler := api.NewPlatformHandler(pool)
	platformHandler.RegisterRoutes(protected)
	dashboardHandler := api.NewDashboardHandler(redisRepo)
	protected.GET("/dashboard/latest", dashboardHandler.DashboardLatest)
	protected.POST("/telemetry", apiHandler.CreateTelemetry)
	protected.GET("/telemetry", apiHandler.ListTelemetry)

	frontendDirectory := os.Getenv("FRONTEND_DIR")
	if frontendDirectory == "" {
		frontendDirectory = filepath.Join("..", "frontend")
	}
	indexPath := filepath.Join(frontendDirectory, "index.html")
	if _, err := os.Stat(indexPath); err == nil {
		router.Static("/static", frontendDirectory)
		router.GET("/", func(c *gin.Context) {
			c.File(indexPath)
		})
	} else {
		router.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"name": "Nephos API", "health": "/healthz"})
		})
	}

	// Start the HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("Nephos listening on http://localhost:%s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownContext); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}
