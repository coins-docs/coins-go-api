package base

import (
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
	"github.com/coins-docs/coins-go-api/util"
)

// Payment Request API endpoint constants
const (
	paymentRequestEndpoint         = "openapi/v3/payment-request/payment-requests"
	getPaymentRequestEndpoint      = "openapi/v3/payment-request/get-payment-request"
	cancelPaymentRequestEndpoint   = "openapi/v3/payment-request/delete-payment-request"
	paymentRequestReminderEndpoint = "openapi/v3/payment-request/payment-request-reminder"
)

// InvoicePaymentClient is the client for Payment Request API operations
type InvoicePaymentClient struct {
	httpClient *HTTPClient
}

// NewInvoicePaymentClient creates a new InvoicePaymentClient
func NewInvoicePaymentClient(cfg *config.CoinsApiConfig) *InvoicePaymentClient {
	return &InvoicePaymentClient{
		httpClient: NewHTTPClient(cfg),
	}
}

// CreatePaymentRequest creates a new payment request
func (c *InvoicePaymentClient) CreatePaymentRequest(request *model.CreatePaymentRequestRequest) (*model.PaymentRequestResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("payer_contact_info", request.PayerContactInfo).
		AddParameter("receiving_account", request.ReceivingAccount).
		AddParameter("amount", request.Amount).
		AddParameter("message", request.Message).
		AddParameter("supported_payment_collectors", request.SupportedPaymentCollectors).
		AddParameter("expires_at", request.ExpiresAt)

	var result model.PaymentRequestResponse
	err := c.httpClient.Post(paymentRequestEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPaymentRequests gets payment request details
func (c *InvoicePaymentClient) GetPaymentRequests(request *model.GetPaymentRequestRequest) (*model.PaymentRequestListResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("id", request.Id).
		AddParameter("start_time", request.StartTime).
		AddParameter("end_time", request.EndTime).
		AddParameter("limit", request.Limit)

	var result model.PaymentRequestListResponse
	err := c.httpClient.Get(getPaymentRequestEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// CancelPaymentRequest cancels a payment request
func (c *InvoicePaymentClient) CancelPaymentRequest(request *model.PaymentRequestOperationRequest) (*model.PaymentRequestResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("id", request.Id)

	var result model.PaymentRequestResponse
	err := c.httpClient.Post(cancelPaymentRequestEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// SendPaymentRequestReminder sends payment request reminder
func (c *InvoicePaymentClient) SendPaymentRequestReminder(request *model.PaymentRequestOperationRequest) (*bool, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("id", request.Id)

	var result bool
	err := c.httpClient.Post(paymentRequestReminderEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
