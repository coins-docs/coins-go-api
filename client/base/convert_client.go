package base

import (
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
	"github.com/coins-docs/coins-go-api/util"
)

// Convert API endpoint URLs
const (
	supportedTradingPairsURL = "openapi/convert/v1/get-supported-trading-pairs"
	getQuoteURL              = "openapi/convert/v1/get-quote"
	acceptQuoteURL           = "openapi/convert/v1/accept-quote"
	queryOrderHistoryURL     = "openapi/convert/v1/query-order-history"
)

// ConvertClient is the client for Convert API operations
type ConvertClient struct {
	httpClient *HTTPClient
}

// NewConvertClient creates a new ConvertClient
func NewConvertClient(cfg *config.CoinsApiConfig) *ConvertClient {
	return &ConvertClient{
		httpClient: NewHTTPClient(cfg),
	}
}

// GetSupportedTradingPairs gets supported trading pairs
func (c *ConvertClient) GetSupportedTradingPairs(request *model.GetSupportedTradingPairsRequest) ([]model.SupportedTradingPair, error) {
	urlBuilder := util.NewUrlBuilder("").
		AddParameter("type", request.Type)

	var response model.GetSupportedTradingPairsResponse
	err := c.httpClient.Post(supportedTradingPairsURL, urlBuilder, &response)
	if err != nil {
		return nil, err
	}
	return response.Data, nil
}

// GetQuote gets conversion quote
func (c *ConvertClient) GetQuote(request *model.GetQuoteRequest) (*model.ConvertQuote, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.GetQuoteResponse
	err := c.httpClient.PostWithBody(getQuoteURL, request, &response)
	if err != nil {
		return nil, err
	}
	return response.Data, nil
}

// AcceptQuote accepts quote and executes conversion
func (c *ConvertClient) AcceptQuote(request *model.AcceptQuoteRequest) (*model.AcceptQuoteResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostWithBody(acceptQuoteURL, request, &response)
	if err != nil {
		return nil, err
	}

	result, err := model.UnmarshalAPIResponseData[model.AcceptQuoteResponse](response)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// QueryOrderHistory queries conversion order history
func (c *ConvertClient) QueryOrderHistory(request *model.GetOrderHistoryRequest) (*model.ConvertOrderHistoryResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostWithBody(queryOrderHistoryURL, request, &response)
	if err != nil {
		return nil, err
	}

	orders, err := model.UnmarshalAPIResponseData[[]model.ConvertOrder](response)
	if err != nil {
		return nil, err
	}
	return &model.ConvertOrderHistoryResponse{Orders: orders}, nil
}
