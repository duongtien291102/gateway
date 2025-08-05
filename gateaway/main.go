package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/proxy"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Error loading .env file")
	}

	authService := getEnv("AUTH_SERVICE_URL", "http://localhost:3001")
	chatService := getEnv("CHAT_SERVICE_URL", "http://localhost:3002")
	gatewayPort := getEnv("GATEWAY_PORT", "8080")

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "*",
		AllowMethods: "*",
	}))

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"": "",
			"": "",
			"": "",
		})
	})

	api := app.Group("/api")

	authGroup := api.Group("/auth")
	authGroup.All("/*", proxy.Balancer(proxy.Config{
		Servers: []string{authService},
		ModifyRequest: func(c *fiber.Ctx) error {
			log.Printf("Proxying to Auth Service: %s", c.Path())
			return nil
		},
		ModifyResponse: func(c *fiber.Ctx) error {
			log.Printf("Auth Service response: %d", c.Response().StatusCode())
			return nil
		},
	}))

	chatGroup := api.Group("/chat")
	chatGroup.All("/*", proxy.Balancer(proxy.Config{
		Servers: []string{chatService},
		ModifyRequest: func(c *fiber.Ctx) error {
			log.Printf("Proxying to Chat Service: %s", c.Path())
			return nil
		},
		ModifyResponse: func(c *fiber.Ctx) error {
			log.Printf("Chat Service response: %d", c.Response().StatusCode())
			return nil
		},
	}))

	app.Use(func(c *fiber.Ctx) error {
		return c.Status(404).JSON(fiber.Map{
			"error": "Route not found",
			"path":  c.Path(),
		})
	})

	log.Printf("API Gateway running on port %s", gatewayPort)
	log.Printf("Auth Service: %s", authService)
	log.Printf("Chat Service: %s", chatService)

	if err := app.Listen(":" + gatewayPort); err != nil {
		log.Fatalf("Failed to start gateway: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
