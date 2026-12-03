package wallet

import (
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterRoutes(app *fiber.App, db *mongo.Database) {
	repository := NewRepository(db)
	service := NewService(repository)
	handler := NewHandler(service)

	app.Post("/accounts", handler.createAccount)
	app.Post("/accounts/:id/deposit", handler.deposit)
	app.Post("/transfers", handler.transfer)
	app.Get("/accounts/:id/balance", handler.balance)
}
