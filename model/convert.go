package model

// GetSupportedTradingPairsRequest represents a request for supported trading pairs
type GetSupportedTradingPairsRequest struct {
	Type string `json:"type,omitempty"`
}

// GetSupportedTradingPairsResponse represents the response wrapper for supported trading pairs
type GetSupportedTradingPairsResponse struct {
	Status *int                   `json:"status,omitempty"`
	Error  string                 `json:"error,omitempty"`
	Data   []SupportedTradingPair `json:"data,omitempty"`
}

// SupportedTradingPair represents a supported trading pair
type SupportedTradingPair struct {
	SourceCurrency  string `json:"sourceCurrency"`
	TargetCurrency  string `json:"targetCurrency"`
	MinSourceAmount string `json:"minSourceAmount"`
	MaxSourceAmount string `json:"maxSourceAmount"`
	Precision       string `json:"precision"`
}

// GetQuoteRequest represents a request for conversion quote
type GetQuoteRequest struct {
	SourceCurrency string `json:"sourceCurrency" validate:"required"`
	TargetCurrency string `json:"targetCurrency" validate:"required"`
	SourceAmount   string `json:"sourceAmount,omitempty"`
	TargetAmount   string `json:"targetAmount,omitempty"`
	Type           string `json:"type,omitempty"`
}

// GetQuoteResponse represents the response wrapper for quote
type GetQuoteResponse struct {
	Status *int          `json:"status,omitempty"`
	Error  string        `json:"error,omitempty"`
	Data   *ConvertQuote `json:"data,omitempty"`
}

// ConvertQuote represents a conversion quote
type ConvertQuote struct {
	QuoteId        string `json:"quoteId"`
	SourceCurrency string `json:"sourceCurrency"`
	TargetCurrency string `json:"targetCurrency"`
	SourceAmount   string `json:"sourceAmount"`
	TargetAmount   string `json:"targetAmount"`
	Price          string `json:"price"`
	Expiry         string `json:"expiry,omitempty"`
}

// AcceptQuoteRequest represents a request to accept a quote
type AcceptQuoteRequest struct {
	QuoteId string `json:"quoteId" validate:"required"`
}

// AcceptQuoteResponse represents the response for accepting a quote
type AcceptQuoteResponse struct {
	OrderId string `json:"orderId"`
	Status  string `json:"status"`
}

// GetOrderHistoryRequest represents a request for convert order history
type GetOrderHistoryRequest struct {
	StartTime *int64 `json:"startTime,omitempty"`
	EndTime   *int64 `json:"endTime,omitempty"`
	Page      *int   `json:"page,omitempty"`
	Size      *int   `json:"size,omitempty"`
}

// ConvertOrderHistoryResponse represents the response for convert order history
type ConvertOrderHistoryResponse struct {
	Orders   []ConvertOrder `json:"orders,omitempty"`
	PageInfo *PageInfo      `json:"pageInfo,omitempty"`
}

// ConvertOrder represents a single convert order in history
type ConvertOrder struct {
	OrderId        string `json:"orderId"`
	QuoteId        string `json:"quoteId"`
	SourceCurrency string `json:"sourceCurrency"`
	TargetCurrency string `json:"targetCurrency"`
	SourceAmount   string `json:"sourceAmount"`
	TargetAmount   string `json:"targetAmount"`
	Price          string `json:"price"`
	Status         string `json:"status"`
	CreatedAt      string `json:"createdAt,omitempty"`
}

// PageInfo represents pagination information
type PageInfo struct {
	CurrentPage *int   `json:"current_page,omitempty"`
	PageSize    *int   `json:"page_size,omitempty"`
	TotalCount  string `json:"total_count,omitempty"`
	TotalPages  *int   `json:"total_pages,omitempty"`
}
