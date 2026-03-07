package domain

import (
	"time"

	"github.com/google/uuid"
)

// Custom types for better type safety and domain clarity
type TransactionType string
type TransactionStatus string

const (
	Transfer   TransactionType = "TRANSFER"
	Deposit    TransactionType = "DEPOSIT"
	Withdrawal TransactionType = "WITHDRAWAL"

	Pending   TransactionStatus = "PENDING"
	Completed TransactionStatus = "COMPLETED"
	Failed    TransactionStatus = "FAILED"
)

// Transaction represents the intent to move value between accounts
type Transaction struct {
	ID                   uuid.UUID
	OriginAccountID      *uuid.UUID // Pointer allows nil for deposits
	DestinationAccountID *uuid.UUID // Pointer allows nil for withdrawals
	Amount               float64
	Type                 TransactionType
	Status               TransactionStatus
	Description          string
	IdempotencyKey       string    // Prevents duplicate processing of the same request
	CreatedAt            time.Time
}