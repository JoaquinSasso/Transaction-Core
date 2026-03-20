package adapter

// TransferRequest defines the JSON structure for a new transfer
type TransferRequest struct {
	OriginID       string  `json:"origin_id"`
	DestinationID  string  `json:"destination_id"`
	Amount         float64 `json:"amount"`
	IdempotencyKey string  `json:"idempotency_key"`
}