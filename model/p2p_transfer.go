package model

// TransferApiRequest represents a P2P transfer request
type TransferApiRequest struct {
	ClientTransferId string `json:"client_transfer_id,omitempty"`
	Account          string `json:"account" validate:"required"`
	TargetAddress    string `json:"target_address" validate:"required"`
	Amount           string `json:"amount" validate:"required"`
	Currency         string `json:"currency,omitempty"`
	Message          string `json:"message,omitempty"`
}

// TransferApiResponse represents a P2P transfer response
type TransferApiResponse struct {
	Transfer *TransferApiVo `json:"transfer,omitempty"`
}

// TransferApiVo represents transfer details
type TransferApiVo struct {
	Id               string `json:"id,omitempty"`
	Status           string `json:"status,omitempty"`
	Account          string `json:"account,omitempty"`
	TargetAddress    string `json:"target_address,omitempty"`
	Amount           string `json:"amount,omitempty"`
	Currency         string `json:"currency,omitempty"`
	Message          string `json:"message,omitempty"`
	ClientTransferId string `json:"client_transfer_id,omitempty"`
}

// TransferRecordApiVo represents transfer record
type TransferRecordApiVo struct {
	Id               string `json:"id,omitempty"`
	Status           string `json:"status,omitempty"`
	Account          string `json:"account,omitempty"`
	TargetAddress    string `json:"target_address,omitempty"`
	Amount           string `json:"amount,omitempty"`
	Currency         string `json:"currency,omitempty"`
	ClientTransferId string `json:"client_transfer_id,omitempty"`
	CreatedAt        string `json:"created_at,omitempty"`
}

// TransferRequest represents transfer query (not used in client, kept for compatibility)
type TransferRequest struct {
	ClientTransferId string `json:"client_transfer_id,omitempty"`
	Page             *int   `json:"page,omitempty"`
	PerPage          *int   `json:"per_page,omitempty"`
}

// P2pTransfer represents a P2P transfer
type P2pTransfer struct {
	Id               string `json:"id,omitempty"`
	Status           string `json:"status,omitempty"`
	Amount           string `json:"amount,omitempty"`
	Currency         string `json:"currency,omitempty"`
	TargetAddress    string `json:"target_address,omitempty"`
	ClientTransferId string `json:"client_transfer_id,omitempty"`
}

// P2pTransferResponse represents P2P transfer response
type P2pTransferResponse struct {
	Transfer *P2pTransfer `json:"transfer,omitempty"`
}

// GetBalancesResponse represents get balances response
type GetBalancesResponse struct {
	CryptoAccounts []CryptoAccount `json:"crypto-accounts,omitempty"`
}

// GetTransfersResponse represents get transfers response
type GetTransfersResponse struct {
	Transfers []TransferRecordApiVo `json:"transfers,omitempty"`
	Total     int                   `json:"total,omitempty"`
}
