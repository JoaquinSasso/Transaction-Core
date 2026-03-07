package domain

import (
	"time"

	"github.com/google/uuid"
)

// Movement represents a single entry in the ledger (Credit or Debit)
type Movement struct {
	ID                   uuid.UUID
	TransactionID        uuid.UUID
	OriginAccountID      uuid.UUID
	DestinationAccountID uuid.UUID
	Amount               float64   // Positive for credit, negative for debit
	CreatedAt            time.Time
}