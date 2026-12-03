package wallet

import (
	"errors"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

type amountRequest struct {
	AmountPaise int64 `json:"amount_paise"`
}

type transferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	AmountPaise   int64  `json:"amount_paise"`
}

func (h *Handler) createAccount(c fiber.Ctx) error {
	account, err := h.service.CreateAccount()
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(account)
}

func (h *Handler) deposit(c fiber.Ctx) error {
	var request amountRequest
	if err := c.Bind().Body(&request); err != nil {
		return fiber.ErrBadRequest
	}

	account, err := h.service.Deposit(c.Params("id"), request.AmountPaise)
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(account)
}

func (h *Handler) transfer(c fiber.Ctx) error {
	var request transferRequest
	if err := c.Bind().Body(&request); err != nil {
		return fiber.ErrBadRequest
	}

	if err := h.service.Transfer(request.FromAccountID, request.ToAccountID, request.AmountPaise); err != nil {
		return writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) balance(c fiber.Ctx) error {
	account, err := h.service.Balance(c.Params("id"))
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(account)
}

func writeError(c fiber.Ctx, err error) error {
	status := fiber.StatusBadRequest
	if errors.Is(err, ErrAccountNotFound) {
		status = fiber.StatusNotFound
	}
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
