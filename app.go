package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/nyros-technologies/wallet-api/internal/features/wallet"
	"go.mongodb.org/mongo-driver/mongo"
)

func newApp(db *mongo.Database) *fiber.App {
	app := fiber.New()
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New())
	wallet.RegisterRoutes(app, db)
	return app
}
