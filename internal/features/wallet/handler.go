package wallet

import (
	"errors"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) createAccount(c fiber.Ctx) error {
	account, err := h.service.CreateAccount()
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"account": account})
}

func (h *Handler) deposit(c fiber.Ctx) error {
	var request amountRequest
	if err := c.Bind().Body(&request); err != nil {
		return writeError(c, fiber.ErrBadRequest)
	}

	account, err := h.service.Deposit(c.Params("id"), request.AmountPaise)
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"account": account})
}

func (h *Handler) transfer(c fiber.Ctx) error {
	var request transferRequest
	if err := c.Bind().Body(&request); err != nil {
		return writeError(c, fiber.ErrBadRequest)
	}

	if err := h.service.Transfer(request.FromAccountID, request.ToAccountID, request.AmountPaise); err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "transfer completed"})
}

func (h *Handler) balance(c fiber.Ctx) error {
	account, err := h.service.Balance(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"account": account})
}

func writeError(c fiber.Ctx, err error) error {
	status := fiber.StatusBadRequest
	if errors.Is(err, ErrAccountNotFound) {
		status = fiber.StatusNotFound
	}
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
