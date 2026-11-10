package model

// CreatePaymentRequestRequest represents create payment request
type CreatePaymentRequestRequest struct {
	PayerContactInfo           string      `json:"payer_contact_info" validate:"required"`
	ReceivingAccount           string      `json:"receiving_account" validate:"required"`
	Amount                     interface{} `json:"amount" validate:"required"`
	Message                    string      `json:"message" validate:"required"`
	SupportedPaymentCollectors interface{} `json:"supported_payment_collectors,omitempty"`
	ExpiresAt                  interface{} `json:"expires_at,omitempty"`
}

// GetPaymentRequestRequest represents get payment request query
type GetPaymentRequestRequest struct {
	Id        interface{} `json:"id,omitempty"`
	StartTime interface{} `json:"start_time,omitempty"`
	EndTime   interface{} `json:"end_time,omitempty"`
	Limit     interface{} `json:"limit,omitempty"`
}

// PaymentRequestOperationRequest represents payment request operation
type PaymentRequestOperationRequest struct {
	Id string `json:"id" validate:"required"`
}

// PaymentRequest represents a payment request
type PaymentRequest struct {
	Id                         string `json:"id,omitempty"`
	PayerContactInfo           string `json:"payer_contact_info,omitempty"`
	ReceivingAccount           string `json:"receiving_account,omitempty"`
	Amount                     string `json:"amount,omitempty"`
	Currency                   string `json:"currency,omitempty"`
	Message                    string `json:"message,omitempty"`
	Status                     string `json:"status,omitempty"`
	SupportedPaymentCollectors string `json:"supported_payment_collectors,omitempty"`
	ExpiresAt                  string `json:"expires_at,omitempty"`
	CreatedAt                  string `json:"created_at,omitempty"`
	UpdatedAt                  string `json:"updated_at,omitempty"`
}

// PaymentRequestResponse represents payment request response
type PaymentRequestResponse struct {
	PaymentRequest *PaymentRequest `json:"payment-request,omitempty"`
}

// PaymentRequestListResponse represents payment request list response
type PaymentRequestListResponse struct {
	PaymentRequests []PaymentRequest `json:"payment-request,omitempty"`
	Total           int              `json:"total,omitempty"`
}

// PaymentResponseVo represents payment response value object
type PaymentResponseVo struct {
	Id     string `json:"id,omitempty"`
	Status string `json:"status,omitempty"`
}
