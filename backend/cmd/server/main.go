package main

import (
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/levelread/backend/internal/handlers"
	"github.com/levelread/backend/internal/kv"
	"github.com/levelread/backend/internal/ratelimit"
)

func main() {
	godotenv.Load()

	app := fiber.New(fiber.Config{
		AppName: "LevelRead",
	})

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: getEnv("ALLOWED_ORIGIN", "http://localhost:4321"),
		AllowMethods: "POST,OPTIONS",
		AllowHeaders: "Content-Type",
	}))

	kvClient := kv.New()

	rps, _ := strconv.ParseFloat(getEnv("RATE_LIMIT_RPS", "1"), 64)
	burst, _ := strconv.Atoi(getEnv("RATE_LIMIT_BURST", "3"))
	rl := ratelimit.New(kvClient, rps, burst)

	handler := handlers.New(rl, kvClient)

	api := app.Group("/api")
	api.Post("/generate", handler.Generate)
	api.Post("/explain", handler.Explain)

	port := getEnv("PORT", "8080")
	log.Printf("Starting server on :%s", port)
	log.Fatal(app.Listen(":" + port))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
