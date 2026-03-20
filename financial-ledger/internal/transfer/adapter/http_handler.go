package adapter

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/joasasso/financial-ledger/internal/transfer/domain"
)

type TransferHandler struct {
	Service *domain.TransferService
}

func (h *TransferHandler) HandleTransfer(c echo.Context) error {
	var req TransferRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	// Parse strings to UUIDs
	originUUID, _ := uuid.Parse(req.OriginID)
	destUUID, _ := uuid.Parse(req.DestinationID)

	// Execute the Domain Logic
	err := h.Service.ExecuteTransfer(c.Request().Context(), originUUID, destUUID, req.Amount, req.IdempotencyKey)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "transfer successful"})
}