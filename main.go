package main

import (
	"chat-fiber/config"
	"chat-fiber/controllers"
	"chat-fiber/handlers"
	"chat-fiber/middleware"
	"chat-fiber/services"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/websocket/v2"
)

func main() {
	// Initialize services
	redisService := services.NewRedisService()
	defer redisService.Close()

	lobbyService := services.NewLobbyService(redisService)

	// Recover lobbies from Redis
	if err := lobbyService.RecoverLobbiesFromRedis(); err != nil {
		log.Printf("⚠️ Lobby recovery failed: %v (continuing with fresh state)", err)
	}

	// Start lobby service and cleanup goroutines
	go lobbyService.Run()
	go lobbyService.CleanupExpiredLobbies()

	// Initialize controllers
	responseController := controllers.NewResponseController()

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(responseController, lobbyService)
	statusHandler := handlers.NewStatusHandler(responseController, lobbyService)
	adminHandler := handlers.NewAdminHandler(responseController, lobbyService)
	wsHandler := handlers.NewWSHandler(lobbyService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Chat Fiber v1.0",
	})

	// Middleware
	app.Use(logger.New())
	app.Use(middleware.CORS())

	// Serve static files
	app.Static("/", "./static")

	// API routes
	api := app.Group("/api")
	api.Post("/login", authHandler.Login)
	api.Get("/status", statusHandler.GetStatus)

	// Admin routes
	admin := api.Group("/admin")
	admin.Post("/clear", adminHandler.ClearAllLobbies)

	// WebSocket route
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws", websocket.New(wsHandler.HandleWebSocket))

	app.Use(func(c *fiber.Ctx) error {
		log.Printf("📥 Request: %s %s from %s | User-Agent: %s",
			c.Method(),
			c.Path(),
			c.IP(),
			c.Get("User-Agent"),
		)
		return c.Next()
	})

	app.Use(logger.New())
	app.Use(middleware.CORS())

	// Start server
	log.Printf("🚀 Fiber server starting on http://localhost%s", config.ServerPort)
	log.Fatal(app.Listen(config.ServerPort))
}
