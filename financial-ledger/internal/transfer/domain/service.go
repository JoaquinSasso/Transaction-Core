package domain

import (
	"context"
	"fmt"
	"github.com/google/uuid"
)

// TransferService handles the business orchestration for moving funds
type TransferService struct {
	accRepo AccountRepository
	txRepo  TransactionRepository
}

// NewTransferService is a constructor (Factory) for the service
func NewTransferService(acc AccountRepository, tx TransactionRepository) *TransferService {
	return &TransferService{
		accRepo: acc,
		txRepo:  tx,
	}
}

// ExecuteTransfer performs the atomic operation of moving money
func (s *TransferService) ExecuteTransfer(ctx context.Context, originID, destID uuid.UUID, amount float64, key string) error {
	// 1. Check Idempotency (Has this been processed before?)
	existing, _ := s.txRepo.GetByIdempotencyKey(ctx, key)
	if existing != nil {
		return fmt.Errorf("transaction already processed with key: %s", key)
	}

// 2. Load accounts from the repository
    origin, err := s.accRepo.GetByID(ctx, originID)
    if err != nil {
        return err
    }
    
    dest, err := s.accRepo.GetByID(ctx, destID)
    if err != nil {
        return err
    }

    // NEW CHECK: Ensure the destination account is ACTIVE
    if dest.Status != "ACTIVE" {
        return fmt.Errorf("destination account is not active")
    }

	// 3. Domain Logic Check
	if !origin.CanWithdraw(amount) {
		return ErrInsufficientFunds
	}

	// 4. Create the Movement objects (Double-Entry logic)
	movements := []Movement{
		{ID: uuid.New(), OriginAccountID: originID, DestinationAccountID: destID, Amount: -amount},
		{ID: uuid.New(), OriginAccountID: destID, DestinationAccountID: originID, Amount: amount},
	}

	// 5. Create the Transaction intent
	tx := &Transaction{
		ID:                   uuid.New(),
		OriginAccountID:      &originID,
		DestinationAccountID: &destID,
		Amount:               amount,
		Type:                 Transfer,
		Status:               Completed,
		IdempotencyKey:       key,
	}

	// 6. Final Step: Ask the repository to save everything atomically
	return s.txRepo.Create(ctx, tx, movements)
}