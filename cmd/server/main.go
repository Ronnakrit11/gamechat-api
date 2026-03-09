package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"

	"github.com/ronnakrit/chat-api/internal/config"
	"github.com/ronnakrit/chat-api/internal/http"
	"github.com/ronnakrit/chat-api/internal/queue"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	// Initialize database
	db, err := storage.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Redis
	rdb, err := storage.NewRedis(cfg.RedisURL)
	if err != nil {
		log.Printf("Failed to connect to Redis: %v", err)
	}

	// Initialize Queue Redis client
	var messageQueue *queue.MessageQueue
	var queueWorker *queue.Worker
	queueRedis, err := queue.NewRedisClient()
	if err != nil {
		log.Printf("Failed to connect to Queue Redis: %v", err)
	} else {
		messageQueue = queue.NewMessageQueue(queueRedis)
		queueWorker = queue.NewWorker(messageQueue)
		log.Println("Queue system initialized")
	}

	// Initialize WebSocket hub
	hub := realtime.NewHub()
	go hub.Run()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		BodyLimit: 20 * 1024 * 1024, // 20MB
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	// Create context for lifecycle management of background workers
	ctx, cancel := context.WithCancel(context.Background())

	// Setup routes and get services for queue processing
	services := http.SetupRoutes(ctx, app, db, rdb, hub, cfg, messageQueue)

	// Start queue worker if available
	if queueWorker != nil && services != nil && services.LineService != nil {
		// Set up incoming message handler
		queueWorker.SetIncomingHandler(func(ctx context.Context, msg *queue.IncomingMessage) error {
			return http.ProcessIncomingMessage(ctx, msg, services.LineService, hub, services.InboxService, services.KnowledgeService, services.AIReplyService, services.AISettingsService, services.FollowUpService, services.GreetingService)
		})
		queueWorker.Start(ctx)
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		log.Println("Shutting down...")
		cancel()
		if queueWorker != nil {
			queueWorker.Stop()
		}
		if queueRedis != nil {
			queueRedis.Close()
		}
		app.Shutdown()
	}()

	log.Printf("Server starting on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
