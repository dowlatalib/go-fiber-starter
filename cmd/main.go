package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/yourusername/go-fiber-starter/config"
	"github.com/yourusername/go-fiber-starter/internal/database"
	"github.com/yourusername/go-fiber-starter/internal/database/sqlc"
	"github.com/yourusername/go-fiber-starter/internal/domain/repository"
	"github.com/yourusername/go-fiber-starter/internal/event"
	"github.com/yourusername/go-fiber-starter/internal/handler"
	"github.com/yourusername/go-fiber-starter/internal/middleware"
	"github.com/yourusername/go-fiber-starter/internal/service"
	"github.com/yourusername/go-fiber-starter/internal/storage"
	"github.com/yourusername/go-fiber-starter/pkg/token"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	pool, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Run migrations
	if err := database.RunMigrations(cfg.DatabaseURL, cfg.MigrationsPath); err != nil {
		log.Printf("Warning: Migration error: %v", err)
	}

	// Connect to Redis
	redisClient, err := database.NewRedisClient(database.RedisConfig{
		Host:     cfg.RedisHost,
		Port:     cfg.RedisPort,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	if err != nil {
		log.Printf("Warning: Redis connection failed: %v (events will be disabled)", err)
	} else {
		defer redisClient.Close()
	}

	// Initialize Minio storage
	minioStorage, err := storage.NewMinioStorage(storage.MinioConfig{
		Endpoint:        cfg.MinioEndpoint,
		AccessKeyID:     cfg.MinioAccessKeyID,
		SecretAccessKey: cfg.MinioSecretAccessKey,
		BucketName:      cfg.MinioBucketName,
		UseSSL:          cfg.MinioUseSSL,
		Region:          cfg.MinioRegion,
	})
	if err != nil {
		log.Printf("Warning: Minio connection failed: %v (file storage will be disabled)", err)
	}

	// Initialize event producer and dispatcher
	var eventDispatcher *event.Dispatcher
	var eventConsumer *event.RedisConsumer
	if redisClient != nil {
		producer := event.NewRedisProducer(redisClient, event.ProducerConfig{
			StreamName: "app-events",
			MaxLen:     10000,
		})
		eventDispatcher = event.NewDispatcher(producer)
		defer eventDispatcher.Close()

		// Initialize event consumer
		eventConsumer, err = event.NewRedisConsumer(redisClient, event.ConsumerConfig{
			StreamName:   "app-events",
			GroupName:    "app-workers",
			ConsumerName: "worker-1",
			BatchSize:    10,
		})
		if err != nil {
			log.Printf("Warning: Failed to create event consumer: %v", err)
		} else {
			// Register event handlers
			exampleHandlers := event.NewExampleHandlers()
			exampleHandlers.RegisterAll(eventConsumer)

			// Start consuming events
			go func() {
				if err := eventConsumer.Start(context.Background()); err != nil {
					log.Printf("Event consumer error: %v", err)
				}
			}()
			defer eventConsumer.Close()
		}
	}

	// Initialize SQLC queries
	queries := sqlc.New(pool)

	// Initialize store with transaction support
	store := repository.NewStore(pool, queries)

	// Initialize token manager
	tokenManager := token.NewManager()

	// Initialize repositories
	userRepo := repository.NewUserRepository(store)
	tokenRepo := repository.NewTokenRepository(store)

	// Initialize services
	authService := service.NewAuthService(userRepo, tokenRepo, tokenManager, cfg)
	userService := service.NewUserService(userRepo)

	var fileService *service.FileService
	if minioStorage != nil {
		fileService = service.NewFileService(minioStorage, eventDispatcher)
	}

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)

	var fileHandler *handler.FileHandler
	if fileService != nil {
		fileHandler = handler.NewFileHandler(fileService)
	}

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:      cfg.AppName,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,
		BodyLimit:    50 * 1024 * 1024, // 50MB
		ErrorHandler: handler.ErrorHandler,
	})

	// Global middlewares
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.AllowedOrigins,
		AllowMethods: "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Auth middleware
	authMiddleware := middleware.NewAuthMiddleware(tokenRepo, tokenManager)

	// Setup routes
	setupRoutes(app, authHandler, userHandler, fileHandler, authMiddleware, eventDispatcher)

	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + cfg.AppPort); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("Server started on port %s", cfg.AppPort)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}

func setupRoutes(
	app *fiber.App,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	fileHandler *handler.FileHandler,
	authMiddleware *middleware.AuthMiddleware,
	eventDispatcher *event.Dispatcher,
) {
	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// API v1 routes
	api := app.Group("/api/v1")

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/logout", authMiddleware.Authenticate, authHandler.Logout)
	auth.Post("/logout-all", authMiddleware.Authenticate, authHandler.LogoutAll)

	// User routes (protected)
	users := api.Group("/users", authMiddleware.Authenticate)
	users.Get("/me", userHandler.GetCurrentUser)
	users.Put("/me", userHandler.UpdateCurrentUser)
	users.Get("/tokens", userHandler.GetUserTokens)

	// File routes (protected)
	if fileHandler != nil {
		files := api.Group("/files", authMiddleware.Authenticate)
		files.Post("/upload", fileHandler.Upload)
		files.Post("/upload/image", fileHandler.UploadImage)
		files.Get("/download", fileHandler.Download)
		files.Get("/stream", fileHandler.StreamFile)
		files.Get("/presigned", fileHandler.GetPresignedURL)
		files.Get("/presigned/upload", fileHandler.GetPresignedUploadURL)
		files.Get("/info", fileHandler.GetInfo)
		files.Get("/", fileHandler.ListFiles)
		files.Delete("/", fileHandler.Delete)
	}

	// Event test route (for development)
	if eventDispatcher != nil {
		api.Post("/events/test", authMiddleware.Authenticate, func(c *fiber.Ctx) error {
			user := middleware.GetAuthenticatedUser(c)
			if user == nil {
				return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
			}

			// Dispatch a test notification event
			err := eventDispatcher.DispatchNotification(
				c.Context(),
				user.ID.String(),
				"Test Notification",
				"This is a test notification from the event system",
				map[string]interface{}{"test": true},
			)
			if err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}

			return c.JSON(fiber.Map{"message": "Event dispatched successfully"})
		})
	}
}
