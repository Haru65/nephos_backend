package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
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
	router.Use(corsMiddleware())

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
		assetsPath := filepath.Join(frontendDirectory, "assets")
		if _, assetsErr := os.Stat(assetsPath); assetsErr == nil {
			router.Static("/assets", assetsPath)
		}
		router.GET("/", func(c *gin.Context) {
			c.File(indexPath)
		})
		router.NoRoute(func(c *gin.Context) {
			if c.Request.Method == http.MethodGet && strings.Contains(c.GetHeader("Accept"), "text/html") {
				c.File(indexPath)
				return
			}
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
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

func corsMiddleware() gin.HandlerFunc {
	configuredOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if configuredOrigins == "" {
		configuredOrigins = "https://iot.zeptac.com,http://localhost:5173"
	}

	allowedOrigins := make(map[string]struct{})
	for _, origin := range strings.Split(configuredOrigins, ",") {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			allowedOrigins[trimmed] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if _, allowed := allowedOrigins[origin]; allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Max-Age", "86400")
			c.Header("Vary", "Origin")
		}

		if c.Request.Method == http.MethodOptions {
			if _, allowed := allowedOrigins[origin]; !allowed {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
