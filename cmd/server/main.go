// cmd/server/main.go
package main

import "github.com/izzydoesit/omaha-backend/internal/models"
import "github.com/izzydoesit/omaha-backend/internal/handlers"
import "github.com/izzydoesit/omaha-backend/internal/storage"
import (
	"log"
	"os"
	"github.com/gofiber/fiber/v2"

	"github.com/joho/godotenv"
	jwtware "github.com/gofiber/jwt/v3"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	} 
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required in env")
	}
	
	db, err := storage.ConnectDB(dsn)
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}
	// Run migrations after connecting to DB
	if err := db.AutoMigrate(&models.Hand{}); err != nil {
		log.Fatalf("DB migration failed: %v", err)
	}

	app := fiber.New()

	// Unprotected route (healthcheck)
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Omaha backend live!")
	})

	// JWT middleware group
	api := app.Group("/api", jwtware.New(jwtware.Config{
		SigningKey: []byte(os.Getenv("JWT_SECRET")),
		TokenLookup: "header: Authorization, query: token, cookie: jwt",
		AuthScheme: "Bearer",
	}))

	// Secure all hands endpoints
	handsHandler := &handlers.HandsHandler{DB: db}
	api.Post("/hands", handsHandler.CreateHand)
	api.Get("/hands", handsHandler.ListHands)
	api.Get("/stats", handsHandler.GetTrainingStats)

	log.Println("Server started on port " + os.Getenv("PORT"))
	log.Fatal(app.Listen(":" + os.Getenv("PORT")))
}

// 4 cards = 8 bytes 
// 100bytes per hand
// 10 hands = 1k
// 10,000 = 1mb
